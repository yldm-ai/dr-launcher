package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"dr-launcher/internal/config"
	"dr-launcher/internal/nobeep"
	"dr-launcher/internal/programs"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

var seed = []programs.Program{
	{Name: "Calculator", Path: `C:\Start Menu\Calculator.lnk`, Ext: "lnk"},
	{Name: "Visual Studio Code", Path: `C:\Start Menu\Visual Studio Code.lnk`, Ext: "lnk"},
	{Name: "Visual Studio 2022", Path: `C:\Start Menu\Visual Studio 2022.lnk`, Ext: "lnk"},
	{Name: "Windows Terminal", Path: `C:\Start Menu\Windows Terminal.lnk`, Ext: "lnk"},
	{Name: "GitHub", Path: `C:\Start Menu\GitHub.url`, Ext: "url"},
	{Name: "Sticky Notes", Path: programs.AppsFolderPrefix + "Microsoft.MicrosoftStickyNotes_8wekyb3d8bbwe!App", Ext: programs.ExtPackaged},
}

// stubLaunches records what the launcher starts instead of starting it:
// a launch as its path, an action as its name and path.
func stubLaunches(t *testing.T) chan string {
	launched := make(chan string, 4)
	record := func(prefix string) func(string) error {
		return func(path string) error { launched <- prefix + path; return nil }
	}
	saved := []any{launchProgram, launchAsAdmin, launchAsUser, openConsole, revealInFolder}
	launchProgram, launchAsAdmin, launchAsUser, openConsole = record(""), record("admin "), record("user "), record("console ")
	revealInFolder = func(_ *core.Scope, path string) { launched <- "folder " + path }
	t.Cleanup(func() {
		launchProgram, launchAsAdmin, launchAsUser = saved[0].(func(string) error), saved[1].(func(string) error), saved[2].(func(string) error)
		openConsole, revealInFolder = saved[3].(func(string) error), saved[4].(func(*core.Scope, string))
	})
	return launched
}

// startLauncher shows the launcher over seed's programs and records what it
// launches instead of starting it.
func startLauncher(t *testing.T) (*nsgotest.App, chan string) {
	t.Helper()
	launched := stubLaunches(t)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		c := NewCatalog(cx)
		c.programs.Set(seed)
		icons := NewIcons(cx)
		icons.load = fakeIcon
		return Launcher(cx, c, icons, config.Default)
	}, nsgotest.Size(WindowWidth, 320),
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "en-US"}))
	return app, launched
}

// TestPlaceholderHidesWhileComposing has an input method compose in the
// search box: its text is not the field's yet, and the placeholder must
// not show beneath it.
func TestPlaceholderHidesWhileComposing(t *testing.T) {
	app, _ := startLauncher(t)
	placeholder := func() string { return app.Find("id:query").Input.Placeholder }
	if placeholder() == "" {
		t.Fatal("the empty box shows no placeholder")
	}
	app.Compose("id:query", "ve")
	app.Settle()
	if got := placeholder(); got != "" {
		t.Errorf("composing shows the placeholder %q", got)
	}
	app.Compose("id:query", "")
	app.Settle()
	if placeholder() == "" {
		t.Error("the placeholder did not come back once the composition was cancelled")
	}
	app.Compose("id:query", "ji")
	app.Commit("id:query", "计")
	app.Settle()
	if got := app.Find("id:query").Text; got != "计" {
		t.Errorf("the box holds %q after the commit", got)
	}
}

// TestDeleteKeysStayQuiet presses Backspace in the empty box, where
// RichEdit, the field on Windows, would beep, and checks the beep went to
// nobeep's stand-in; and that the delete keys still edit: after typing,
// after Select All and after an input method's commit.
func TestDeleteKeysStayQuiet(t *testing.T) {
	if err := nobeep.Silence(); err != nil {
		t.Fatal(err)
	}
	app, _ := startLauncher(t)
	text := func() string { return app.Find("id:query").Text }
	before := nobeep.Silenced()
	app.Key("backspace")
	app.Settle()
	if got := text(); got != "" {
		t.Fatalf("Backspace in the empty box leaves %q", got)
	}
	// Only RichEdit beeps; headless tests have none.
	if nsgotest.Target() == "windows" && nobeep.Silenced() == before {
		t.Error("RichEdit did not ask to beep at Backspace in the empty box, or nobeep missed it")
	}

	app.Type("id:query", "abc")
	app.Settle()
	app.Key("backspace")
	app.Settle()
	if got := text(); got != "ab" {
		t.Fatalf("Backspace after typing abc leaves %q, want ab", got)
	}
	// Select All is the field's own on a target; the headless one has none.
	onTarget := nsgotest.Target() != ""
	if onTarget {
		app.Key("ctrl+a")
		app.Key("backspace")
		app.Settle()
		if got := text(); got != "" {
			t.Fatalf("Backspace after Ctrl+A leaves %q, want nothing", got)
		}
	} else {
		app.Clear("id:query")
	}
	app.Compose("id:query", "weixin")
	app.Commit("id:query", "微信")
	app.Settle()
	app.Key("backspace")
	app.Settle()
	if got := text(); got != "微" {
		t.Fatalf("Backspace after committing 微信 leaves %q, want 微", got)
	}
	if onTarget {
		app.Type("id:query", "x")
		app.Key("ctrl+a")
		app.Key("delete")
		app.Settle()
		if got := text(); got != "" {
			t.Fatalf("Delete after Ctrl+A leaves %q, want nothing", got)
		}
	}
}

// TestWidthStaysFixed lays the launcher out in a surface wider than it, as
// the panel that fits its content does: its width must not follow the
// results, nor a row's buttons appearing under the pointer.
func TestWidthStaysFixed(t *testing.T) {
	long := programs.Program{Name: "Visual Studio Code - Insiders With A Very Long Name Indeed",
		Path: `C:\Start Menu\Visual Studio Code - Insiders.lnk`, Ext: "lnk"}
	stubLaunches(t)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		c := NewCatalog(cx)
		c.programs.Set(append([]programs.Program{long}, seed...))
		return Launcher(cx, c, NewIcons(cx), config.Default)
	}, nsgotest.Size(1200, 600), nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "en-US"}))

	width := func(step string) {
		t.Helper()
		if got := app.Find("id:launcher").Frame.Size.Width; got != WindowWidth {
			t.Errorf("%s: the launcher is %v wide, want %v", step, got, WindowWidth)
		}
	}
	width("empty")
	app.Type("id:query", "visual")
	app.Settle()
	width("with results")
	row := app.Find("id:result-" + long.Name).Frame.Size.Width
	app.Hover("id:result-Visual Studio Code")
	app.Settle()
	width("hovering a result")
	if got := app.Find("id:result-" + long.Name).Frame.Size.Width; got != row {
		t.Errorf("a row went from %v to %v wide as another showed its buttons", row, got)
	}
	app.Hover("id:result-" + long.Name)
	app.Settle()
	width("hovering the long result")
	if !app.Exists("id:console-" + long.Name) {
		t.Error("the long result shows no buttons under the pointer")
	}
}

// fakeIcon draws a colored circle for Calculator and Visual Studio Code
// and has none for the rest.
func fakeIcon(path string, size int) (*image.RGBA, error) {
	var c color.RGBA
	switch path {
	case seed[0].Path:
		c = color.RGBA{0x10, 0x7c, 0x10, 0xff}
	case seed[1].Path:
		c = color.RGBA{0x00, 0x78, 0xd4, 0xff}
	default:
		return nil, errors.New("no icon")
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	r := float64(size) / 2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if dx, dy := float64(x)+0.5-r, float64(y)+0.5-r; dx*dx+dy*dy <= r*r {
				img.SetRGBA(x, y, c)
			}
		}
	}
	return img, nil
}

func waitLaunch(t *testing.T, launched chan string) string {
	t.Helper()
	select {
	case p := <-launched:
		return p
	case <-time.After(2 * time.Second):
		t.Fatal("nothing was launched")
		return ""
	}
}

func TestTypeAndLaunch(t *testing.T) {
	app, launched := startLauncher(t)
	if app.Exists("id:result-Calculator") {
		t.Fatal("results show before anything is typed")
	}

	app.Type("id:query", "vsc")
	app.Settle()
	if !app.Exists("id:result-Visual Studio Code") {
		t.Fatal("vsc does not list Visual Studio Code")
	}
	if app.Exists("id:result-Calculator") {
		t.Fatal("vsc lists Calculator")
	}

	app.Key("enter")
	if got, want := waitLaunch(t, launched), seed[1].Path; got != want {
		t.Fatalf("Enter launched %q, want %q", got, want)
	}
}

func TestArrowKeysMoveSelection(t *testing.T) {
	app, launched := startLauncher(t)
	app.Type("id:query", "visual studio")
	app.Settle()
	if !app.Exists("id:result-Visual Studio Code") || !app.Exists("id:result-Visual Studio 2022") {
		t.Fatal("visual studio does not list both Visual Studios")
	}

	// Down then Up comes back to the first result; Down again picks the
	// second.
	app.Key("down")
	app.Key("up")
	app.Key("down")
	app.Key("enter")
	first := programs.Search(seed, "visual studio", config.Default().Search.MaxResults)
	if got, want := waitLaunch(t, launched), first[1].Path; got != want {
		t.Fatalf("Down, Up, Down, Enter launched %q, want the second result %q", got, want)
	}
}

func TestNoResults(t *testing.T) {
	app, _ := startLauncher(t)
	app.Type("id:query", "vsc")
	app.Settle()
	if !app.Exists("id:results") {
		t.Fatal("vsc shows no result list")
	}
	// As in PowerToys Run, a query matching nothing leaves the search box
	// alone.
	app.Clear("id:query")
	app.Type("id:query", "zzzz")
	app.Settle()
	if app.Exists("id:results") {
		t.Fatal("the result list shows for a query matching nothing")
	}
}

func TestSubtitles(t *testing.T) {
	app, _ := startLauncher(t)
	app.Type("id:query", "calc")
	app.Settle()
	if got := app.Find("id:subtitle-Calculator").Text; got != "Application" {
		t.Errorf("Calculator's subtitle reads %q, want Application", got)
	}
	app.Clear("id:query")
	app.Type("id:query", "git")
	app.Settle()
	if got := app.Find("id:subtitle-GitHub").Text; got != "Internet shortcut application" {
		t.Errorf("GitHub's subtitle reads %q, want Internet shortcut application", got)
	}
}

func TestContextActions(t *testing.T) {
	app, launched := startLauncher(t)
	app.Type("id:query", "vsc")
	app.Settle()
	// The selected result shows its buttons; each runs with its key or a
	// press.
	for _, id := range []string{"admin", "user", "folder", "console"} {
		if !app.Exists("id:" + id + "-Visual Studio Code") {
			t.Errorf("the selected result has no %s button", id)
		}
	}
	app.Key("ctrl+shift+enter")
	if got, want := waitLaunch(t, launched), "admin "+seed[1].Path; got != want {
		t.Errorf("Ctrl+Shift+Enter ran %q, want %q", got, want)
	}
	app.Press("id:console-Visual Studio Code")
	if got, want := waitLaunch(t, launched), "console "+seed[1].Path; got != want {
		t.Errorf("the console button ran %q, want %q", got, want)
	}
}

func TestInternetShortcutActions(t *testing.T) {
	app, launched := startLauncher(t)
	app.Type("id:query", "github")
	app.Settle()
	if app.Exists("id:admin-GitHub") || app.Exists("id:user-GitHub") {
		t.Error("an Internet shortcut offers to run as another account")
	}
	if !app.Exists("id:folder-GitHub") {
		t.Error("an Internet shortcut has no folder button")
	}
	app.Key("ctrl+shift+enter")
	app.Key("ctrl+shift+e")
	if got, want := waitLaunch(t, launched), "folder "+seed[4].Path; got != want {
		t.Errorf("Ctrl+Shift+Enter then Ctrl+Shift+E ran %q, want only %q", got, want)
	}
}

// TestPackagedAppActions shows a packaged app without buttons, its keys
// doing nothing, and Enter starting it by its AppsFolder path.
func TestPackagedAppActions(t *testing.T) {
	app, launched := startLauncher(t)
	app.Type("id:query", "sticky")
	app.Settle()
	for _, id := range []string{"admin", "user", "folder", "console"} {
		if app.Exists("id:" + id + "-Sticky Notes") {
			t.Errorf("a packaged app has a %s button", id)
		}
	}
	app.Key("ctrl+shift+e")
	app.Key("enter")
	if got, want := waitLaunch(t, launched), seed[5].Path; got != want {
		t.Errorf("Ctrl+Shift+E then Enter ran %q, want only %q", got, want)
	}
}

// TestListScrolls shows four results, as PowerToys Run does by default,
// and scrolls the rest to the selection.
func TestListScrolls(t *testing.T) {
	stubLaunches(t)
	var many []programs.Program
	for i := 1; i <= 8; i++ {
		name := fmt.Sprintf("App %d", i)
		many = append(many, programs.Program{Name: name, Path: `C:\Start Menu\` + name + ".lnk", Ext: "lnk"})
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		c := NewCatalog(cx)
		c.programs.Set(many)
		icons := NewIcons(cx)
		icons.load = fakeIcon
		return Launcher(cx, c, icons, config.Default)
	}, nsgotest.Size(WindowWidth, 600), nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "en-US"}))
	app.Type("id:query", "app")
	app.Settle()
	list := app.Find("id:results").WindowFrame()
	if list.Size.Height != listMaxHeight(4) {
		t.Fatalf("the list is %v high, want %v", list.Size.Height, listMaxHeight(4))
	}
	inView := func(name string) bool {
		r := app.Find("id:result-" + name).WindowFrame()
		return r.Origin.Y >= list.Origin.Y && r.Origin.Y+r.Size.Height <= list.Origin.Y+list.Size.Height
	}
	if !inView("App 1") || inView("App 6") {
		t.Fatal("the list does not start at its first result")
	}
	for range 5 {
		app.Key("down")
	}
	app.Settle()
	if !inView("App 6") {
		t.Error("the sixth result, selected, is out of view")
	}
	app.Key("up")
	app.Key("up")
	app.Key("up")
	app.Key("up")
	app.Key("up")
	app.Settle()
	if !inView("App 1") {
		t.Error("the first result, selected again, is out of view")
	}
}
func TestIconsReplaceGlyphs(t *testing.T) {
	app, _ := startLauncher(t)
	app.Type("id:query", "visual")
	app.Settle()
	// Visual Studio Code's icon arrives from another goroutine; Visual
	// Studio 2022 has none and keeps its glyph.
	app.WaitFor("id:icon-Visual Studio Code", 2*time.Second)
	if app.Exists("id:glyph-Visual Studio Code") {
		t.Error("Visual Studio Code still shows its glyph beside its icon")
	}
	if !app.Exists("id:glyph-Visual Studio 2022") {
		t.Error("Visual Studio 2022, without an icon, shows no glyph")
	}
}

// TestScreenshots captures the launcher in light and dark under nsgo test
// -target windows; headless it only logs.
func TestScreenshots(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			stubLaunches(t)

			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				c := NewCatalog(cx)
				c.programs.Set(seed)
				icons := NewIcons(cx)
				icons.load = fakeIcon
				return Launcher(cx, c, icons, config.Default)
			}, nsgotest.Size(WindowWidth, 4+SearchBoxHeight+3+1+listMaxHeight(4)), nsgotest.Environment(core.Environment{
				OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "zh-Hans", Dark: dark}))
			app.Type("id:query", "s")
			app.Settle()
			app.Key("down")
			app.WaitFor("id:icon-Visual Studio Code", 2*time.Second)
			app.Screenshot("launcher-" + name)
		})
	}
}

func TestPressLaunches(t *testing.T) {
	app, launched := startLauncher(t)
	app.Type("id:query", "term")
	app.Settle()
	app.Press("id:result-Windows Terminal")
	if got, want := waitLaunch(t, launched), seed[3].Path; got != want {
		t.Fatalf("pressing the row launched %q, want %q", got, want)
	}
}
