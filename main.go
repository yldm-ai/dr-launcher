// Command dr-launcher is a keyboard launcher for Windows in the spirit of
// Flow Launcher (https://github.com/Flow-Launcher/Flow.Launcher) and
// PowerToys Run (https://github.com/microsoft/PowerToys), built with NSGo
// (https://github.com/nsgo-dev/nsgo): a global shortcut shows a search
// box, typing finds Start Menu programs with Flow Launcher's fuzzy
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
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"dr-launcher/internal/config"
	"dr-launcher/internal/nobeep"
	"dr-launcher/internal/traypin"
	"dr-launcher/locales"
)

// trayIcon is the notification area's icon, drawn at 32 px by
// tools/genicon so it stays sharp.
//
//go:embed assets/tray.png
var trayIcon []byte

// menuDelay lets the system's own tray menu, which NSGo opens empty on a
// right click, finish before the app's menu takes the focus.
const menuDelay = 150 * time.Millisecond

func main() {
	// The search box must not beep at a key it can do nothing with, as
	// PowerToys Run's does not.
	if err := nobeep.Silence(); err != nil {
		log.Printf("silencing RichEdit: %v", err)
	}
	nsgo.Run(App, nsgo.HideDock())
}

// App opens the launcher panel, its global shortcut, its tray icon and
// menu, and follows the settings file. The app keeps running with no
// window shown, until Quit in the tray menu.
func App(app *core.Scope) {
	desktop.SetShutdownMode(app, desktop.ShutdownOnExplicit)

	path, err := config.DefaultPath()
	if err != nil {
		log.Printf("settings stay in memory: %v", err)
	}
	settings := OpenSettings(app, path)
	catalog := NewCatalog(app)
	catalog.Reload()
	icons := NewIcons(app)

	app.Effect(func() {
		switch settings.Get().Appearance.Theme {
		case "light":
			app.SetAppearance(core.AppearanceLight)
		case "dark":
			app.SetAppearance(core.AppearanceDark)
		default:
			app.SetAppearance(core.AppearanceSystem)
		}
	})

	// As PowerToys Run's window: 640 wide, as high as its content, with
	// Windows 11's rounded corners and shadow, over the backdrop chosen.
	launcher := desktop.OpenPanel(app, desktop.PanelOptions{Width: WindowWidth, Height: launcherMaxHeight, FitContent: true,
		HideOnBlur: true, Material: material(core.Untracked(app, settings.Get).Appearance.Backdrop)},
		func(cx *core.Scope) core.Node { return Launcher(cx, catalog, icons, settings.Get) })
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

	// The shortcut is registered anew, in a scope of its own, each time
	// the settings change it.
	hotkey := core.NewSignal[*desktop.HotKey](app, nil)
	var hotkeyScope *core.Scope
	app.Effect(func() {
		key := settings.Get().General.Hotkey
		if hotkeyScope != nil {
			hotkeyScope.Dispose()
		}
		hotkeyScope = app.Child()
		hotkeyScope.Run(func() { hotkey.Set(desktop.RegisterHotKey(hotkeyScope, key, toggle)) })
	})
	hotkeyState := func() core.HotKeyState { return hotkey.Get().State() }
	app.Effect(func() {
		key := core.Untracked(app, settings.Get).General.Hotkey
		switch hotkeyState() {
		case desktop.HotKeyRegistered:
			log.Printf("global shortcut %s registered", key)
		case desktop.HotKeyTaken:
			log.Printf("global shortcut %s is taken by another app", key)
		case desktop.HotKeyUnsupported:
			log.Printf("global shortcut %s is unsupported here", key)
		}
	})

	// Launch at login follows the setting; at startup only an "on" is
	// applied, so a run that never chose leaves the system's state alone.
	first := true
	app.Effect(func() {
		on := settings.Get().General.LaunchAtLogin
		if first && !on {
			first = false
			return
		}
		first = false
		desktop.SetLaunchAtLogin(app, on)
	})

	deps := SettingsDeps{Catalog: catalog, Hotkey: hotkeyState}
	openSettings := func() { openSettingsWindow(app, settings, deps) }

	// The tray icon's menu is the app's own panel, on Mica.
	menu := desktop.OpenPanel(app, desktop.PanelOptions{Width: 360, Height: 400, FitContent: true, HideOnBlur: true,
		Material: core.WindowMaterialMica},
		func(cx *core.Scope) core.Node {
			return TrayMenu(cx, func() []menuItem {
				key := settings.Get().General.Hotkey
				items := []menuItem{
					{id: "show", icon: lucide.Search, label: locales.ShowLauncher(cx), shortcut: key, run: show},
					{id: "reload", icon: lucide.RefreshCw, label: locales.ReloadPrograms(cx), run: catalog.Reload},
					{id: "settings", icon: lucide.Settings, label: locales.OpenSettings(cx), run: openSettings},
				}
				if s := hotkeyState(); s == desktop.HotKeyTaken || s == desktop.HotKeyUnsupported {
					items = append(items, menuItem{id: "hotkey-taken", icon: lucide.TriangleAlert, disabled: true,
						label: locales.HotkeyUnavailable(cx, cx.KeyLabel(key))})
				}
				return append(items, menuItem{id: "sep", separator: true},
					menuItem{id: "quit", icon: lucide.Power, label: locales.Quit(cx), run: app.Quit})
			})
		})

	var tray *desktop.Tray
	tray = desktop.NewTray(app, desktop.TrayOptions{
		Icon:    trayIcon,
		Tooltip: locales.TrayTooltip(app, app.KeyLabel(core.Untracked(app, settings.Get).General.Hotkey)),
		OnClick: show,
		// NSGo calls Menu on a right click; the empty menu it gets back
		// shows nothing, and the app's own shows above the icon instead.
		Menu: func() []desktop.MenuItem {
			at, ok := tray.ClickBounds()
			go func() {
				time.Sleep(menuDelay)
				app.Post(func() {
					if ok && menu.ShowAt(at, core.PlaceTop) == nil {
						return
					}
					menu.Show()
				})
			}()
			return nil
		},
	})
	app.Effect(func() {
		tray.SetTooltip(locales.TrayTooltip(app, app.KeyLabel(settings.Get().General.Hotkey)))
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
