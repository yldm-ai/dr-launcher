package main

import (
	"errors"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"dr-launcher/internal/programs"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

var seed = []programs.Program{
	{Name: "Calculator", Path: `C:\Start Menu\Calculator.lnk`, Ext: "lnk"},
	{Name: "Visual Studio Code", Path: `C:\Start Menu\Visual Studio Code.lnk`, Ext: "lnk"},
	{Name: "Visual Studio 2022", Path: `C:\Start Menu\Visual Studio 2022.lnk`, Ext: "lnk"},
	{Name: "Windows Terminal", Path: `C:\Start Menu\Windows Terminal.lnk`, Ext: "lnk"},
}

// startLauncher shows the launcher over seed's programs and records what it
// launches instead of starting it.
func startLauncher(t *testing.T) (*nsgotest.App, chan string) {
	t.Helper()
	launched := make(chan string, 4)
	old := launchProgram
	launchProgram = func(path string) error { launched <- path; return nil }
	t.Cleanup(func() { launchProgram = old })

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		c := NewCatalog(cx)
		c.programs.Set(seed)
		icons := NewIcons(cx)
		icons.load = fakeIcon
		return Launcher(cx, c, icons)
	}, nsgotest.Size(680, 600),
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "en-US"}))
	return app, launched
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
	first := programs.Search(seed, "visual studio", MaxResults)
	if got, want := waitLaunch(t, launched), first[1].Path; got != want {
		t.Fatalf("Down, Up, Down, Enter launched %q, want the second result %q", got, want)
	}
}

func TestNoResults(t *testing.T) {
	app, _ := startLauncher(t)
	app.Type("id:query", "zzzz")
	app.Settle()
	if !app.Exists("id:no-results") {
		t.Fatal("no message shows for a query matching nothing")
	}
	if got := app.Find("id:no-results").Text; got != "No matching programs" {
		t.Fatalf("the message reads %q", got)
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
			launched := make(chan string, 1)
			old := launchProgram
			launchProgram = func(path string) error { launched <- path; return nil }
			t.Cleanup(func() { launchProgram = old })
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				c := NewCatalog(cx)
				c.programs.Set(seed)
				icons := NewIcons(cx)
				icons.load = fakeIcon
				return Launcher(cx, c, icons)
			}, nsgotest.Size(680, 420), nsgotest.Environment(core.Environment{
				OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "zh-Hans", Dark: dark}))
			app.Type("id:query", "vi")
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
