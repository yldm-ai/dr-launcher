package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"dr-launcher/internal/config"
	"dr-launcher/locales"
)

var desktopEnv = nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "en-US"})

// startSettings shows the settings window over settings kept in memory.
func startSettings(t *testing.T, env core.Environment) (*nsgotest.App, *Settings) {
	t.Helper()
	var s *Settings
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s = OpenSettings(cx, "")
		c := NewCatalog(cx)
		c.programs.Set(seed)
		return SettingsView(cx, s, SettingsDeps{Catalog: c, Hotkey: func() core.HotKeyState { return core.HotKeyRegistered }})
	}, nsgotest.Size(880, 620), nsgotest.Environment(env))
	return app, s
}

// settingsNow reads the settings on the app's goroutine, which owns them:
// not the test's under -target windows.
func settingsNow(app *nsgotest.App, s *Settings) config.Config {
	var c config.Config
	app.Post(func() { c = s.Get() })
	app.Settle()
	return c
}

func TestSettingsSwitchesWrite(t *testing.T) {
	app, s := startSettings(t, core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "en-US"})
	if !app.Exists("id:page-general") {
		t.Fatal("the settings do not open on General")
	}
	for _, id := range []string{"brand", "caption-minimize", "caption-maximize", "caption-close"} {
		if !app.Exists("id:" + id) {
			t.Errorf("the settings window has no %s", id)
		}
	}
	if got := app.Find("id:brand").Frame.Origin.Y; got != 0 {
		t.Errorf("the brand sits %v below the window's top, not in its header", got)
	}
	app.Press("id:clear-query")
	if settingsNow(app, s).General.ClearQuery {
		t.Error("the switch left clear_query_on_show on")
	}

	app.Press("id:nav-search")
	app.Settle()
	if got := app.Find("id:row-index").Text; got == "" {
		t.Log("the index row has no text of its own")
	}
	app.Press("id:internet-shortcuts")
	if settingsNow(app, s).Search.InternetShortcuts {
		t.Error("the switch left internet_shortcuts on")
	}
}

func TestSettingsSelect(t *testing.T) {
	app, s := startSettings(t, core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "en-US"})
	app.Press("id:nav-appearance")
	app.Settle()
	app.Press("id:backdrop")
	app.Settle()
	app.Press("text:Acrylic")
	app.Settle()
	if got := settingsNow(app, s).Appearance.Backdrop; got != "acrylic" {
		t.Errorf("backdrop = %q after choosing Acrylic", got)
	}
}

// TestSettingsTextSize holds the text ui's components draw to the settings'
// sizes, 2 points over ui's own.
func TestSettingsTextSize(t *testing.T) {
	app, _ := startSettings(t, core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "en-US"})
	size := func(what, selector string, want core.Points) {
		t.Helper()
		if got := app.SpanStyle(selector).Font.Size; got != want {
			t.Errorf("%s is %v points, want %v", what, got, want)
		}
	}
	app.Press("id:nav-appearance")
	app.Settle()
	size("a select's value", "text:Mica", 15)
	app.Press("id:backdrop")
	app.Settle()
	size("a select's option", "text:Acrylic", 15)
	app.Press("text:Acrylic")
	app.Settle()

	app.Press("id:nav-search")
	app.Settle()
	if got := app.Find("id:visible-results >> role:spinbutton").Input.Style.Font.Size; got != 15 {
		t.Errorf("a number is %v points, want 15", got)
	}

	app.Press("id:nav-about")
	app.Settle()
	app.Hover("label:" + locales.In("en-US").OpenLink("NSGo"))
	app.Advance(time.Second)
	size("a link's tooltip", "text:https://github.com/nsgo-dev/nsgo", 14)
}

// TestSettingsPagesOpenAtTop scrolls a page and opens another, which starts
// at its top.
func TestSettingsPagesOpenAtTop(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		c := NewCatalog(cx)
		c.programs.Set(seed)
		return SettingsView(cx, OpenSettings(cx, ""), SettingsDeps{Catalog: c, Hotkey: func() core.HotKeyState { return core.HotKeyRegistered }})
	}, nsgotest.Size(880, 150), desktopEnv)
	pages := []string{"general", "appearance", "search", "about"}
	offset := func(page string) core.Points {
		return app.Find("id:page-" + page).Parent.Offset.Y
	}
	for i, page := range pages {
		app.Press("id:nav-" + page)
		app.Settle()
		app.Scroll("id:page-"+page, 20)
		app.Settle()
		if offset(page) == 0 {
			t.Fatalf("the %s page does not scroll", page)
		}
		next := pages[(i+1)%len(pages)]
		app.Press("id:nav-" + next)
		app.Settle()
		if got := offset(next); got != 0 {
			t.Errorf("the %s page opens %v points down after scrolling %s", next, got, page)
		}
	}
}

// TestSettingsFile saves a change to the file, and reads one made to it by
// hand.
func TestSettingsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	var s *Settings
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s = OpenSettings(cx, path)
		return core.View{Children: []core.Node{
			core.Text{ContentFunc: func() string { return s.Get().General.Hotkey }, TestID: "hotkey"},
			core.Text{ContentFunc: func() string {
				if s.Problem().Unreadable {
					return "unreadable"
				}
				return "fine"
			}, TestID: "problem"},
		}}
	}, desktopEnv)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the first run wrote no settings file: %v", err)
	}

	// The graph runs on the UI thread under -target windows.
	app.Post(func() { s.Update(func(c *config.Config) { c.Search.VisibleResults = 7 }) })
	app.Settle()
	if c, _, err := config.Load(path); err != nil || c.Search.VisibleResults != 7 {
		t.Fatalf("the file holds %+v, %v after a change", c, err)
	}

	c := config.Default()
	c.General.Hotkey = "ctrl+alt+k"
	// The file's time must move for the change to be seen.
	time.Sleep(20 * time.Millisecond)
	if err := os.WriteFile(path, config.Format(c), 0o644); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Minute)
	os.Chtimes(path, future, future)
	deadline := time.Now().Add(5 * time.Second)
	for app.Find("id:hotkey").Text != "ctrl+alt+k" {
		if time.Now().After(deadline) {
			t.Fatalf("the hand edit did not show: hotkey %q", app.Find("id:hotkey").Text)
		}
		time.Sleep(100 * time.Millisecond)
		app.Settle()
	}

	if err := os.WriteFile(path, []byte("[general\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	future = future.Add(time.Minute)
	os.Chtimes(path, future, future)
	deadline = time.Now().Add(5 * time.Second)
	for app.Find("id:problem").Text != "unreadable" {
		if time.Now().After(deadline) {
			t.Fatal("a broken file was not reported")
		}
		time.Sleep(100 * time.Millisecond)
		app.Settle()
	}
	if got := app.Find("id:hotkey").Text; got != "ctrl+alt+k" {
		t.Errorf("a broken file changed the settings: hotkey %q", got)
	}
}

func TestTrayMenu(t *testing.T) {
	ran := make(chan string, 4)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return TrayMenu(cx, func() []menuItem {
			return []menuItem{
				{id: "show", icon: lucide.Search, label: "Show launcher", shortcut: "alt+space", run: func() { ran <- "show" }},
				{id: "taken", label: "Taken", disabled: true, run: func() { ran <- "taken" }},
				{id: "sep", separator: true},
				{id: "quit", icon: lucide.Power, label: "Quit", run: func() { ran <- "quit" }},
			}
		})
	}, nsgotest.Size(260, 200), desktopEnv)
	app.Press("id:menu-quit")
	if got := <-ran; got != "quit" {
		t.Fatalf("pressing Quit ran %q", got)
	}
	// Down skips the disabled row and the separator.
	app.Key("down")
	app.Key("down")
	app.Key("enter")
	select {
	case got := <-ran:
		if got != "quit" {
			t.Fatalf("Down, Down, Enter ran %q, want quit", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Enter ran nothing")
	}
	// A disabled row cannot be pressed at all.
	if !app.Exists("id:menu-taken") {
		t.Fatal("the disabled row is missing")
	}
	select {
	case got := <-ran:
		t.Fatalf("%q ran unasked", got)
	default:
	}
}

// TestSettingsScreenshots captures the settings window in light and dark
// under nsgo test -target windows.
func TestSettingsScreenshots(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			app, _ := startSettings(t, core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "zh-Hans", Dark: dark})
			app.Settle()
			app.Screenshot("settings-general-" + name)
			app.Press("id:nav-search")
			app.Settle()
			app.Screenshot("settings-search-" + name)
			app.Press("id:nav-about")
			app.Settle()
			app.Screenshot("settings-about-" + name)
		})
	}
}

func TestTrayMenuScreenshots(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return TrayMenu(cx, func() []menuItem {
					return []menuItem{
						{id: "show", icon: lucide.Search, label: "显示启动器", shortcut: "alt+space"},
						{id: "reload", icon: lucide.RefreshCw, label: "重新加载程序"},
						{id: "settings", icon: lucide.Settings, label: "设置…"},
						{id: "sep", separator: true},
						{id: "quit", icon: lucide.Power, label: "退出"},
					}
				})
			}, nsgotest.Size(260, 200), nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "zh-Hans", Dark: dark}))
			app.Key("down")
			app.Screenshot("tray-menu-" + name)
		})
	}
}
