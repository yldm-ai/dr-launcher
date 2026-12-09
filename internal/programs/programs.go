// Package programs finds the programs the user can launch and searches
// them.
//
// What it scans follows the Start Menu source of Flow Launcher's Program
// plugin (Plugins/Flow.Launcher.Plugin.Program/Programs/Win32.cs,
// https://github.com/Flow-Launcher/Flow.Launcher, Copyright (c) 2019
// Flow-Launcher, Copyright (c) 2015 Wox, MIT License; see
// THIRD_PARTY_NOTICES.md): the user's and all users' Start Menu folders,
// recursively, for shortcuts (.lnk), Internet shortcuts (.url), ClickOnce
// references (.appref-ms) and executables (.exe), each named by its file
// name. This is a new implementation in Go, not a translation: it does not
// resolve shortcut targets, read descriptions or watch the folders.
//
// Packaged lists the packaged apps, such as Microsoft Store apps, which
// have no Start Menu file, and Search also finds programs by the common
// names in Aliases.
package programs

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"dr-launcher/internal/matcher"
)

// Program is a launchable entry.
type Program struct {
	// Name is the file name without its extension, as the Start Menu
	// shows it, or a packaged app's display name.
	Name string
	// Path is the file to open: the shortcut, not its target. A packaged
	// app's is its AUMID under AppsFolderPrefix, which ShellExecute starts
	// and the Shell reads the icon of.
	Path string
	// Ext is the lower-case extension without the dot, such as "lnk", or
	// ExtPackaged for a packaged app.
	Ext string
}

// ExtPackaged is a packaged app's Ext.
const ExtPackaged = "appx"

// AppsFolderPrefix is the Shell path packaged apps' AUMIDs are under.
const AppsFolderPrefix = `shell:AppsFolder\`

// IsPackaged reports whether p is a packaged app rather than a file.
func (p Program) IsPackaged() bool { return p.Ext == ExtPackaged }

// IsAUMID reports whether s is a packaged app's AUMID: a package family
// name, which is the package's name, an underscore and its publisher's
// 13-character ID, then "!" and the app's ID.
func IsAUMID(s string) bool {
	family, app, ok := strings.Cut(s, "!")
	if !ok || app == "" || strings.ContainsAny(s, `\/`) {
		return false
	}
	i := strings.LastIndexByte(family, '_')
	if i <= 0 || len(family)-i-1 != 13 {
		return false
	}
	for _, r := range family[i+1:] {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// Hit is a program matching a query.
type Hit struct {
	Program
	Score int
	// Indices are the matched runes in Name, for highlighting; none when
	// only one of the program's aliases matched.
	Indices []int
}

// Suffixes are the file types Scan collects, as Flow Launcher's default
// program suffixes.
var Suffixes = []string{"lnk", "url", "appref-ms", "exe"}

// StartMenuDirs returns the user's and all users' Start Menu program
// folders that exist.
func StartMenuDirs() []string {
	var dirs []string
	for _, base := range []string{os.Getenv("APPDATA"), os.Getenv("ProgramData")} {
		if base == "" {
			continue
		}
		dir := filepath.Join(base, "Microsoft", "Windows", "Start Menu", "Programs")
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// Scan walks dirs for programs, skipping what it cannot read. A name found
// twice, as when a program has a shortcut for the user and for all users,
// keeps its first.
func Scan(dirs []string) []Program {
	want := map[string]bool{}
	for _, s := range Suffixes {
		want[s] = true
	}
	seen := map[string]bool{}
	var out []Program
	for _, dir := range dirs {
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if d != nil && d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				return nil
			}
			ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
			if !want[ext] {
				return nil
			}
			name := strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))
			key := strings.ToLower(name)
			if name == "" || seen[key] {
				return nil
			}
			seen[key] = true
			out = append(out, Program{Name: name, Path: path, Ext: ext})
			return nil
		})
	}
	sortByName(out)
	return out
}

// All is the Start Menu's programs and the packaged apps. A packaged app
// named as a Start Menu program is left out, the shortcut kept.
func All() []Program { return Merge(Scan(StartMenuDirs()), Packaged()) }

// Merge adds to progs the extra programs whose names it doesn't have yet,
// and sorts them all by name.
func Merge(progs, extra []Program) []Program {
	seen := make(map[string]bool, len(progs))
	for _, p := range progs {
		seen[strings.ToLower(p.Name)] = true
	}
	out := append([]Program(nil), progs...)
	for _, p := range extra {
		key := strings.ToLower(p.Name)
		if p.Name == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, p)
	}
	sortByName(out)
	return out
}

func sortByName(ps []Program) {
	sort.SliceStable(ps, func(i, j int) bool { return strings.ToLower(ps[i].Name) < strings.ToLower(ps[j].Name) })
}

// Search returns at most limit programs matching query, best first, those
// scoring the same in name order. A program matches by its name or by one
// of its Aliases, whichever scores more. An empty query matches nothing.
func Search(progs []Program, query string, limit int) []Hit {
	if strings.TrimSpace(query) == "" {
		return nil
	}
	var hits []Hit
	for _, p := range progs {
		r := matcher.Match(query, p.Name, matcher.PrecisionRegular)
		hit := Hit{Program: p, Score: r.Score()}
		if r.PrecisionMet() {
			hit.Indices = r.Indices
		}
		// An alias may rank the program higher; the name keeps its
		// highlight if it matched too.
		for _, a := range Aliases(p.Name) {
			hit.Score = max(hit.Score, matcher.Match(query, a, matcher.PrecisionRegular).Score())
		}
		if hit.Score == 0 {
			continue
		}
		hits = append(hits, hit)
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}
