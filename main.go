// Command dr-launcher is a keyboard launcher for Windows in the spirit of
// Flow Launcher (https://github.com/Flow-Launcher/Flow.Launcher), built
// with NSGo (https://github.com/nsgo-dev/nsgo): a global shortcut shows a
// search box, typing finds Start Menu programs with Flow Launcher's fuzzy
// matching, and Enter starts the selected one.
package main

import (
	_ "embed"
	"log"
	"os"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"

	"dr-launcher/internal/traypin"
	"dr-launcher/locales"
)

// Hotkey shows and hides the launcher from any app; Alt+Space is Flow
// Launcher's default.
const Hotkey = "alt+space"

// trayIcon is the notification area's icon, drawn at 32 px by
// tools/genicon so it stays sharp.
//
//go:embed assets/tray.png
var trayIcon []byte

func main() { nsgo.Run(App, nsgo.HideDock()) }

// App opens the launcher panel, its global shortcut and its tray icon. The
// app keeps running with no window shown, until Quit in the tray menu.
func App(app *core.Scope) {
	desktop.SetShutdownMode(app, desktop.ShutdownOnExplicit)

	catalog := NewCatalog(app)
	catalog.Reload()
	icons := NewIcons(app)

	// As PowerToys Run's window: 640 wide, as high as its content, with
	// Windows 11's rounded corners and shadow, over Mica.
	launcher := desktop.OpenPanel(app, desktop.PanelOptions{Width: WindowWidth,
		Height: 4 + SearchBoxHeight + 3 + 1 + ListMaxHeight, FitContent: true,
		HideOnBlur: true, Material: core.WindowMaterialMica},
		func(cx *core.Scope) core.Node { return Launcher(cx, catalog, icons) })
	show := func() {
		desktop.CursorPoint(app, func(p core.Point, ok bool) {
			if at, ok := launcherAnchor(desktop.Monitors(app), p, ok); ok && launcher.ShowAt(at, core.PlaceBottom) == nil {
				return
			}
			launcher.Show()
		})
	}
	toggle := func() {
		if launcher.Visible() {
			launcher.Hide()
		} else {
			show()
		}
	}

	hotkey := desktop.RegisterHotKey(app, Hotkey, toggle)
	app.Effect(func() {
		switch hotkey.State() {
		case desktop.HotKeyRegistered:
			log.Printf("global shortcut %s registered", Hotkey)
		case desktop.HotKeyTaken:
			log.Printf("global shortcut %s is taken by another app", Hotkey)
		case desktop.HotKeyUnsupported:
			log.Printf("global shortcut %s is unsupported here", Hotkey)
		}
	})

	tray := desktop.NewTray(app, desktop.TrayOptions{
		Icon:    trayIcon,
		Tooltip: locales.TrayTooltip(app, app.KeyLabel(Hotkey)),
		OnClick: show,
		Menu: func() []desktop.MenuItem {
			items := []desktop.MenuItem{
				{Label: locales.ShowLauncher(app), OnSelect: show},
				{Label: locales.ReloadPrograms(app), OnSelect: catalog.Reload},
			}
			if s := hotkey.State(); s == desktop.HotKeyTaken || s == desktop.HotKeyUnsupported {
				items = append(items, desktop.MenuItem{Label: locales.HotkeyUnavailable(app, app.KeyLabel(Hotkey)), Disabled: true})
			}
			return append(items, desktop.MenuItem{Separator: true},
				desktop.MenuItem{Label: locales.Quit(app), OnSelect: app.Quit})
		},
	})
	app.Effect(func() {
		if tray.Visible() {
			log.Print("tray icon added")
			go pinTray()
		} else {
			log.Print("tray icon not shown: the taskbar has no notification area yet")
		}
	})
}

// pinTray keeps the tray icon on the taskbar instead of the overflow
// Windows 11 puts new icons in, the first time Windows lists it; the
// user's own choice, made later in Settings or by dragging, stays.
func pinTray() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	// Windows lists a new icon a moment after it is added.
	for range 10 {
		found, pinned, err := traypin.Pin(exe)
		switch {
		case err != nil:
			log.Printf("pin tray icon: %v", err)
			return
		case pinned:
			log.Print("tray icon pinned to the taskbar")
			return
		case found:
			return // the user already chose where it goes
		}
		time.Sleep(time.Second)
	}
	log.Printf("pin tray icon: Windows has not listed %s", exe)
}
