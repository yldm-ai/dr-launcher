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
	// shows it.
	Name string
	// Path is the file to open: the shortcut, not its target.
	Path string
	// Ext is the lower-case extension without the dot, such as "lnk".
	Ext string
}

// Hit is a program matching a query.
type Hit struct {
	Program
	Score int
	// Indices are the matched runes in Name, for highlighting.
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
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// Search returns at most limit programs matching query, best first, those
// scoring the same in name order. An empty query matches nothing.
func Search(progs []Program, query string, limit int) []Hit {
	if strings.TrimSpace(query) == "" {
		return nil
	}
	var hits []Hit
	for _, p := range progs {
		r := matcher.Match(query, p.Name, matcher.PrecisionRegular)
		if !r.PrecisionMet() {
			continue
		}
		hits = append(hits, Hit{Program: p, Score: r.Score(), Indices: r.Indices})
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}
