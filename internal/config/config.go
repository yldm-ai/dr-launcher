// Package config reads and writes DR Launcher's settings, a TOML file
// the settings window edits and the user may edit by hand.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config is every setting. It is comparable, so a signal can hold it.
type Config struct {
	General    General    `toml:"general"`
	Appearance Appearance `toml:"appearance"`
	Search     Search     `toml:"search"`
}

// General is how the launcher is reached.
type General struct {
	// Hotkey shows and hides the launcher, in NSGo's key form, such as
	// "alt+space".
	Hotkey string `toml:"hotkey"`
	// LaunchAtLogin starts DR Launcher when the user signs in.
	LaunchAtLogin bool `toml:"launch_at_login"`
	// ClearQuery empties the search box each time the launcher shows.
	ClearQuery bool `toml:"clear_query_on_show"`
}

// Appearance is how the windows look.
type Appearance struct {
	// Theme is "system", "light" or "dark".
	Theme string `toml:"theme"`
	// Backdrop is the material behind the launcher: "mica", "acrylic" or
	// "none".
	Backdrop string `toml:"backdrop"`
}

// Search is what the launcher lists.
type Search struct {
	// VisibleResults is how many results show before the list scrolls.
	VisibleResults int `toml:"visible_results"`
	// MaxResults is how many results the list holds.
	MaxResults int `toml:"max_results"`
	// InternetShortcuts lists Start Menu .url files.
	InternetShortcuts bool `toml:"internet_shortcuts"`
}

// The values Theme and Backdrop take.
var (
	Themes    = []string{"system", "light", "dark"}
	Backdrops = []string{"mica", "acrylic", "none"}
)

// The ranges VisibleResults and MaxResults keep to.
const (
	MinVisibleResults, MaxVisibleResults = 1, 10
	MinMaxResults, MaxMaxResults         = 10, 100
)

// Default is the settings before the user changes any: PowerToys Run's
// look with Flow Launcher's shortcut.
func Default() Config {
	return Config{
		General:    General{Hotkey: "alt+space", ClearQuery: true},
		Appearance: Appearance{Theme: "system", Backdrop: "mica"},
		Search:     Search{VisibleResults: 4, MaxResults: 30, InternetShortcuts: true},
	}
}

var (
	modifiers = []string{"ctrl", "alt", "shift", "meta"}
	keyName   = regexp.MustCompile(`^([a-z0-9]|f([1-9]|1[0-9]|2[0-4])|space|enter|tab|backspace|delete|insert|home|end|pageup|pagedown|up|down|left|right)$`)
)

// NormalizeHotkey returns key lowercased with its modifiers in NSGo's
// order, ctrl, alt, shift, meta; ok is false unless it is one or more
// modifiers and one key, which a global shortcut needs.
func NormalizeHotkey(key string) (string, bool) {
	parts := strings.Split(strings.ToLower(strings.ReplaceAll(key, " ", "")), "+")
	name := parts[len(parts)-1]
	if len(parts) < 2 || !keyName.MatchString(name) {
		return "", false
	}
	var mods []string
	for _, m := range modifiers {
		if slices.Contains(parts[:len(parts)-1], m) {
			mods = append(mods, m)
		}
	}
	for _, p := range parts[:len(parts)-1] {
		if !slices.Contains(modifiers, p) {
			return "", false
		}
	}
	return strings.Join(append(mods, name), "+"), true
}

// Normalized returns c with every value valid: an unknown or missing one
// is its default, a number out of range is clamped. It returns what it
// changed, for the user to read.
func (c Config) Normalized() (Config, []string) {
	d := Default()
	var fixed []string
	fix := func(key string, got any) { fixed = append(fixed, fmt.Sprintf("%s = %v", key, got)) }
	if k, ok := NormalizeHotkey(c.General.Hotkey); ok {
		c.General.Hotkey = k
	} else {
		fix("general.hotkey", fmt.Sprintf("%q", c.General.Hotkey))
		c.General.Hotkey = d.General.Hotkey
	}
	if !slices.Contains(Themes, c.Appearance.Theme) {
		fix("appearance.theme", fmt.Sprintf("%q", c.Appearance.Theme))
		c.Appearance.Theme = d.Appearance.Theme
	}
	if !slices.Contains(Backdrops, c.Appearance.Backdrop) {
		fix("appearance.backdrop", fmt.Sprintf("%q", c.Appearance.Backdrop))
		c.Appearance.Backdrop = d.Appearance.Backdrop
	}
	if v := clamp(c.Search.VisibleResults, MinVisibleResults, MaxVisibleResults); v != c.Search.VisibleResults {
		fix("search.visible_results", c.Search.VisibleResults)
		c.Search.VisibleResults = v
	}
	if v := clamp(c.Search.MaxResults, MinMaxResults, MaxMaxResults); v != c.Search.MaxResults {
		fix("search.max_results", c.Search.MaxResults)
		c.Search.MaxResults = v
	}
	return c, fixed
}

func clamp(v, lo, hi int) int { return min(max(v, lo), hi) }

// DefaultPath is where the settings live: DR Launcher\config.toml in the
// user's roaming application data.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "DR Launcher", "config.toml"), nil
}

// Parse reads settings from TOML. Keys it leaves out keep their defaults;
// values it gets wrong are fixed, and fixed lists them.
func Parse(data []byte) (c Config, fixed []string, err error) {
	c = Default()
	md, err := toml.Decode(string(data), &c)
	if err != nil {
		return Default(), nil, err
	}
	c, fixed = c.Normalized()
	for _, k := range md.Undecoded() {
		fixed = append(fixed, k.String()+" (unknown)")
	}
	return c, fixed, nil
}

// Load reads the settings at path: the defaults, and no error, where there
// is no file yet.
func Load(path string) (Config, []string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Default(), nil, nil
	}
	if err != nil {
		return Default(), nil, err
	}
	return Parse(data)
}

// Format writes c as TOML, each key under a comment saying what it does.
// Every string is a key name or one of a few words, so it needs no
// escaping.
func Format(c Config) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, `# DR Launcher settings. The settings window writes this file; you can
# also edit it by hand, and DR Launcher picks up the change.

[general]
# The global shortcut that shows the launcher, such as "alt+space" or
# "ctrl+shift+space": modifiers (ctrl, alt, shift, meta) and one key.
hotkey = %q
# Start DR Launcher when you sign in to Windows.
launch_at_login = %t
# Empty the search box each time the launcher shows.
clear_query_on_show = %t

[appearance]
# "system", "light" or "dark".
theme = %q
# The material behind the launcher: "mica", "acrylic" or "none".
backdrop = %q

[search]
# How many results show before the list scrolls (%d to %d).
visible_results = %d
# How many results the list holds (%d to %d).
max_results = %d
# List Internet shortcuts (.url) from the Start Menu.
internet_shortcuts = %t
`, c.General.Hotkey, c.General.LaunchAtLogin, c.General.ClearQuery,
		c.Appearance.Theme, c.Appearance.Backdrop,
		MinVisibleResults, MaxVisibleResults, c.Search.VisibleResults,
		MinMaxResults, MaxMaxResults, c.Search.MaxResults, c.Search.InternetShortcuts)
	return b.Bytes()
}

// Save writes c to path, creating its folder, through a temporary file so
// a reader never sees half of it.
func Save(path string, c Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*.toml")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(Format(c)); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
