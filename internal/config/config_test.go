package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	c := Default()
	c.General.Hotkey = "ctrl+shift+space"
	c.General.LaunchAtLogin = true
	c.Appearance.Theme = "dark"
	c.Appearance.Backdrop = "acrylic"
	c.Search.VisibleResults = 6
	c.Search.InternetShortcuts = false
	got, fixed, err := Parse(Format(c))
	if err != nil || len(fixed) > 0 {
		t.Fatalf("Parse(Format(c)) failed: %v, fixed %v", err, fixed)
	}
	if got != c {
		t.Fatalf("round trip = %+v, want %+v", got, c)
	}
}

func TestParseFixes(t *testing.T) {
	got, fixed, err := Parse([]byte(`
[general]
hotkey = "Space+Alt"
[appearance]
theme = "pink"
[search]
visible_results = 99
colour = 1
`))
	if err != nil {
		t.Fatal(err)
	}
	want := Default()
	want.Search.VisibleResults = MaxVisibleResults
	if got != want {
		t.Errorf("Parse = %+v, want %+v", got, want)
	}
	if len(fixed) != 4 {
		t.Errorf("fixed = %q, want the hotkey, the theme, visible_results and the unknown key", fixed)
	}
}

func TestPartialFileKeepsDefaults(t *testing.T) {
	got, fixed, err := Parse([]byte("[search]\nmax_results = 50\n"))
	if err != nil || len(fixed) > 0 {
		t.Fatalf("Parse failed: %v, fixed %v", err, fixed)
	}
	want := Default()
	want.Search.MaxResults = 50
	if got != want {
		t.Errorf("Parse = %+v, want %+v", got, want)
	}
}

func TestNormalizeHotkey(t *testing.T) {
	for in, want := range map[string]string{
		"alt+space": "alt+space", "Shift+Ctrl+K": "ctrl+shift+k", "meta + alt + f12": "alt+meta+f12",
		"space": "", "alt+": "", "alt+hyper": "", "fn+space": "",
	} {
		got, ok := NormalizeHotkey(in)
		if got != want || ok != (want != "") {
			t.Errorf("NormalizeHotkey(%q) = %q, %v, want %q", in, got, ok, want)
		}
	}
}

func TestLoadAndSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.toml")
	if c, _, err := Load(path); err != nil || c != Default() {
		t.Fatalf("Load of no file = %+v, %v, want the defaults", c, err)
	}
	c := Default()
	c.Search.MaxResults = 77
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	if got, _, err := Load(path); err != nil || got != c {
		t.Fatalf("Load after Save = %+v, %v, want %+v", got, err, c)
	}
	if err := os.WriteFile(path, []byte("not toml ["), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, _, err := Load(path); err == nil || got != Default() {
		t.Fatalf("Load of a broken file = %+v, %v, want the defaults and an error", got, err)
	}
}
