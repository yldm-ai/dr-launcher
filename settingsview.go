package main

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"log"
	"slices"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"dr-launcher/internal/config"
	"dr-launcher/internal/programs"
	"dr-launcher/locales"
)

// openPath opens a file or folder as Explorer would; tests replace it.
var openPath = programs.Launch

// hotkeyChoices are the shortcuts the settings offer; one written in the
// file by hand is offered too.
var hotkeyChoices = []string{"alt+space", "ctrl+space", "alt+shift+space", "ctrl+alt+space", "ctrl+shift+space"}

// SettingsDeps is what the settings window shows besides the settings:
// the programs found, and the global shortcut's registration.
type SettingsDeps struct {
	Catalog *Catalog
	Hotkey  func() core.HotKeyState
}

// The settings window's text is 2 points larger than NSGo's ui defaults.
// Most of its components read these type styles as they render, and only the
// settings window uses them: the launcher and the tray menu draw their own.
// Those that copied the defaults into styles of their own before init runs
// are enlarged by settingsSelect, settingsNumber and settingsTooltip.
func init() {
	ui.TypeCaption = core.Style{FontSize: 12 + 2, LineHeight: 16 + 3}
	ui.TypeBody = core.Style{FontSize: 13 + 2, LineHeight: 18 + 3}
	ui.TypeLabel = core.Style{FontSize: 13 + 2, LineHeight: 18 + 3, FontWeight: ui.Medium}
}

// The sizes of the settings' own text, 2 points over the ui components'.
const (
	settingsHeaderSize = 13 + 2
	settingsNavSize    = 13 + 2
	settingsBrandSize  = 14 + 2
	settingsNoteSize   = 13 + 2
)

// settingsDetail is a FormRow's detail line, 11.5 in NSGo's ui.
var settingsDetail = core.Style{FontSize: 11.5 + 2, LineHeight: 15 + 3}

// SettingsView is the settings window, laid out as NSGo's gallery: a
// sidebar of pages on the window's Mica beside the selected page's cards.
// Every control writes the settings file at once.
func SettingsView(cx *core.Scope, s *Settings, deps SettingsDeps) core.Node {
	page := core.NewSignal(cx, "general")
	pages := []struct {
		id    string
		icon  func() *core.SVG
		title func(*core.Scope) string
		body  func(*core.Scope, *Settings, SettingsDeps) []core.Node
	}{
		{"general", lucide.Settings, locales.NavGeneral, generalPage},
		{"appearance", lucide.Palette, locales.NavAppearance, appearancePage},
		{"search", lucide.Search, locales.NavSearch, searchPage},
		{"about", lucide.Info, locales.NavAbout, aboutPage},
	}
	var items []ui.SidebarItem
	for _, p := range pages {
		// The item's own content, for its larger label.
		label := core.Text{Content: p.title(cx), MaxLines: 1,
			Style: core.Style{FontSize: settingsNavSize, FontWeight: ui.Regular, FlexGrow: 1, FlexShrink: core.Shrink(1), Color: core.ColorText}}
		items = append(items, ui.SidebarItem{ID: p.id, Text: p.title(cx), Icon: p.icon, TestID: "nav-" + p.id,
			Content: core.Group{settingsIcon(p.icon, 18, core.ColorAccent), label}})
	}
	if desktop.IsAvailable(cx) {
		// captionButtons draws them instead.
		desktop.SetWindowControls(cx, desktop.WindowControls{Hidden: true})
	}
	return ui.SidebarShell{TestID: "settings", DefaultWidth: 240, MinWidth: 200, MaxWidth: 320,
		SidebarActions: []core.Node{brand(cx)},
		Sidebar: []core.Node{ui.Sidebar{TestID: "settings-nav", Sections: []ui.SidebarSection{{Items: items}},
			Selected: page.Get, OnSelect: page.Set}},
		Header: []core.Node{core.Text{ContentFunc: func() string {
			for _, p := range pages {
				if p.id == page.Get() {
					return p.title(cx)
				}
			}
			return ""
		}, Style: core.Style{FontSize: settingsHeaderSize, FontWeight: ui.Bold, Color: core.ColorText}}},
		Actions: []core.Node{captionButtons(cx)},
		Content: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			id := page.Get()
			return core.Func(func(cx *core.Scope) core.Node {
				var body []core.Node
				for _, p := range pages {
					if p.id == id {
						body = p.body(cx, s, deps)
					}
				}
				// A page's own TestID keeps the Dynamic from handing it the
				// native scroll view, and so the offset, of the one before.
				return core.Scroll{TestID: "scroll-" + id, Style: ui.FillRest, Children: []core.Node{core.View{TestID: "page-" + id,
					Style:    core.Style{Padding: core.Symmetric(20, 24), Gap: 24, MaxWidth: core.Pt(760)},
					Children: append([]core.Node{problemNote(cx, s)}, body...)}}}
			})
		})},
	}
}

// brand is the app's icon and name in the sidebar's header, the window's
// top left corner, as Windows 11's own apps put theirs in the title bar.
// The header still drags the window through it.
func brand(cx *core.Scope) core.Node {
	return core.View{TestID: "brand", Style: core.Style{Position: core.Absolute, Left: core.Pt(14), Top: core.Pt(0), Bottom: core.Pt(0),
		Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, PointerEvents: core.PointerEventsNone},
		Children: []core.Node{
			core.Image{Source: core.ImageSource{Pixels: logo(), Size: core.Size{Width: 20, Height: 20}},
				Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}},
			core.Text{ContentFunc: func() string { return locales.AppName(cx) },
				Style: core.Style{FontSize: settingsBrandSize, FontWeight: ui.Semibold, Color: core.ColorText}},
		}}
}

// The Segoe Fluent Icons glyphs of Windows 11's caption buttons: ChromeMinimize, ChromeMaximize, ChromeRestore and ChromeClose
// (https://learn.microsoft.com/windows/apps/design/style/segoe-fluent-icons-font).
const (
	glyphChromeMinimize = "\ue921"
	glyphChromeMaximize = "\ue922"
	glyphChromeRestore  = "\ue923"
	glyphChromeClose    = "\ue8bb"
)

// The caption buttons' size, Windows 11's.
const (
	captionButtonWidth  = 46
	captionButtonHeight = 32
)

// captionButtons are the window's minimize, maximize and close buttons, as
// Windows 11 draws them: 46 by 32 at the window's top right, their glyphs
// 10 pt from Segoe Fluent Icons, a subtle fill under the pointer, and red
// under it for close. NSGo's own, which it draws with lines, are hidden.
func captionButtons(cx *core.Scope) core.Node {
	dark := func() bool { return cx.Env().Dark() }
	// The maximize button is the system's to Windows (snapMaximize), which
	// says when the pointer is over it or presses it.
	maxHovered, maxPressed := core.NewSignal(cx, false), core.NewSignal(cx, false)
	snapMaximize(cx, maxHovered, maxPressed)
	button := func(id string, glyph func() string, label func() string, press func(), closing bool) core.Node {
		maximize := id == "maximize"
		return core.View{TestID: "caption-" + id, Role: core.RoleButton, LabelFunc: label, NoFocus: true,
			Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
			OnPress: func(core.PressEvent) { press() },
			Tooltip: base.Tooltip{Placement: core.PlaceBottom, Children: []core.Node{
				core.Text{ContentFunc: label, Style: core.Style{FontSize: 12}}}},
			StyleFunc: func() core.Style {
				fill, pressed := core.Color(0x00000010), core.Color(0x0000000a)
				if dark() {
					fill, pressed = 0xffffff10, 0xffffff0a
				}
				s := core.Style{Width: core.Pt(captionButtonWidth), Height: core.Pt(captionButtonHeight), AlignItems: core.AlignCenter,
					JustifyContent: core.JustifyCenter, Color: core.ColorText, Hover: &core.Style{Background: fill}, Active: &core.Style{Background: pressed}}
				switch {
				case closing:
					s.Hover = &core.Style{Background: 0xc42b1cff, Color: 0xffffffff}
					s.Active = &core.Style{Background: 0xc42b1ce6, Color: 0xffffffb3}
				case maximize && maxPressed.Get():
					s.Background = pressed
				case maximize && maxHovered.Get():
					s.Background = fill
				}
				return s
			},
			Children: []core.Node{core.Text{ContentFunc: glyph,
				Style: core.Style{FontFamily: fontSymbols, FontSize: 10, LineHeight: 10}}},
		}
	}
	fixed := func(s string) func() string { return func() string { return s } }
	return core.View{TestID: "caption-buttons", Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Direction: core.Row, ZIndex: 3},
		Children: []core.Node{
			button("minimize", fixed(glyphChromeMinimize), func() string { return locales.Minimize(cx) }, func() { desktop.MinimizeWindow(cx) }, false),
			button("maximize", func() string {
				if desktop.Maximized(cx) {
					return glyphChromeRestore
				}
				return glyphChromeMaximize
			}, func() string {
				if desktop.Maximized(cx) {
					return locales.Restore(cx)
				}
				return locales.Maximize(cx)
			}, func() { desktop.ToggleMaximize(cx) }, false),
			button("close", fixed(glyphChromeClose), func() string { return locales.Close(cx) }, func() { desktop.CloseWindow(cx) }, true),
		}}
}

// logo is the tray icon's picture, premultiplied for core.Image.
var logo = func() func() *image.RGBA {
	var img *image.RGBA
	return func() *image.RGBA {
		if img == nil {
			src, err := png.Decode(bytes.NewReader(trayIcon))
			if err != nil {
				log.Printf("logo: %v", err)
				return image.NewRGBA(image.Rect(0, 0, 1, 1))
			}
			img = image.NewRGBA(src.Bounds())
			draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)
		}
		return img
	}
}()

// problemNote says what was wrong with the settings file, while something
// was.
func problemNote(cx *core.Scope, s *Settings) core.Node {
	return core.Show{When: func() bool { return s.Problem().Text != "" }, Then: func(cx *core.Scope) core.Node {
		return core.View{TestID: "settings-problem", Style: core.Style{Direction: core.Row, Gap: 10, Padding: core.Symmetric(10, 12), CornerRadius: 8, BorderWidth: 1,
			BorderColor: core.ColorWarning.WithAlpha(0.5), Background: core.ColorWarning.WithAlpha(0.12)}, Children: []core.Node{
			settingsIcon(lucide.TriangleAlert, 16, core.ColorWarning),
			core.Text{ContentFunc: func() string {
				if p := s.Problem(); p.Unreadable {
					return locales.SettingsUnreadable(cx, p.Text)
				} else {
					return locales.SettingsFixed(cx, p.Text)
				}
			}, Style: core.Style{FontSize: settingsNoteSize, FontWeight: ui.Regular, Color: core.ColorText}},
		}}
	}}
}

// sectionTitle heads a group of rows, as FormSection's Title does at 12
// points, 2 larger, and so close above its card that it reads as the card's.
func sectionTitle(title string) core.Node {
	return core.Text{Content: title, Role: core.RoleHeader, Style: core.Style{FontSize: 12 + 2, FontWeight: ui.Medium, Color: core.ColorTextMuted,
		Padding: core.Edges{Left: 4}, Margin: core.Edges{Bottom: -16}}}
}

// settingsSelect is s with its options' text in ui.TypeBody, as its field's.
func settingsSelect(s ui.Select[string]) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		node := s.Render(cx)
		b, ok := node.(base.Select)
		if !ok {
			return node
		}
		option := b.RenderItem
		b.RenderItem = func(e base.SelectEntry) core.Node {
			node := option(e)
			row, ok := node.(core.View)
			if !ok {
				return node
			}
			for i, child := range row.Children {
				if text, ok := child.(core.Text); ok {
					text.Style = text.Style.Merge(ui.TypeBody)
					row.Children[i] = text
				}
			}
			return row
		}
		return b
	})
}

// settingsNumber is n with its number in ui.TypeBody.
func settingsNumber(n ui.NumberInput) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		node := n.Render(cx)
		if b, ok := node.(base.NumberInput); ok {
			b.InputStyle = b.InputStyle.Merge(ui.TypeBody)
			return b
		}
		return node
	})
}

// settingsTooltip is ui's tooltip with its text in ui.TypeCaption.
func settingsTooltip(cx *core.Scope, text string) core.Node {
	return core.View{
		Style:     core.Style{CornerRadius: ui.RadiusSmall, Padding: core.Symmetric(4, 8), MaxWidth: core.Pt(280), Background: core.ColorText},
		StyleFunc: func() core.Style { return core.Style{Shadows: ui.FinOf(cx).Raised().Shadows} },
		Children:  []core.Node{core.Text{Content: text, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorBackground})}},
	}
}

// linkButton opens url, which its tooltip says.
func linkButton(name, url string) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		node := ui.IconButton{Icon: lucide.ExternalLink, Label: locales.OpenLink(cx, name), Tooltip: func() string { return url },
			OnPress: func() { cx.OpenURL(url, nil) }}.Render(cx)
		if b, ok := node.(base.Button); ok {
			b.Tooltip = settingsTooltip(cx, url)
			return b
		}
		return node
	})
}

// settingsIcon is a Lucide glyph size points square in color.
func settingsIcon(svg func() *core.SVG, size core.Points, color core.Color) core.Node {
	return core.Icon{SVG: svg(), Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), Color: color}}
}

// update returns a function that changes one setting.
func update[T any](s *Settings, set func(c *config.Config, v T)) func(T) {
	return func(v T) { s.Update(func(c *config.Config) { set(c, v) }) }
}

func generalPage(cx *core.Scope, s *Settings, deps SettingsDeps) []core.Node {
	hotkey := func() string { return s.Get().General.Hotkey }
	options := func() []ui.Option[string] {
		keys := hotkeyChoices
		if k := hotkey(); !slices.Contains(keys, k) {
			keys = append(slices.Clone(keys), k)
		}
		var out []ui.Option[string]
		for _, k := range keys {
			out = append(out, ui.Option[string]{Value: k, Label: cx.KeyLabel(k), TestID: "hotkey-" + k})
		}
		return out
	}
	hotkeyState := func() string {
		label := cx.KeyLabel(hotkey())
		switch deps.Hotkey() {
		case core.HotKeyRegistered:
			return locales.HotkeyRegistered(cx, label)
		case core.HotKeyTaken, core.HotKeyUnsupported:
			return locales.HotkeyUnavailable(cx, label)
		}
		return locales.HotkeyPending(cx, label)
	}
	return []core.Node{
		ui.FormSection{Children: []core.Node{
			ui.FormRow{DetailStyle: settingsDetail, Icon: lucide.Keyboard, Title: locales.HotkeyTitle(cx), DetailFunc: func() string {
				return locales.HotkeyDetail(cx) + "\n" + hotkeyState()
			}, TestID: "row-hotkey",
				Control: settingsSelect(ui.Select[string]{OptionsFunc: options, Value: hotkey, Label: locales.HotkeyTitle(cx), TestID: "hotkey",
					OnChange: update(s, func(c *config.Config, k string) { c.General.Hotkey = k }), Style: core.Style{Width: core.Pt(180)}})},
			ui.FormRow{DetailStyle: settingsDetail, Icon: lucide.Power, Title: locales.LaunchAtLogin(cx), Detail: locales.LaunchAtLoginDetail(cx),
				Control: ui.Switch{Checked: func() bool { return s.Get().General.LaunchAtLogin }, Label: locales.LaunchAtLogin(cx), TestID: "launch-at-login",
					OnChange: update(s, func(c *config.Config, on bool) { c.General.LaunchAtLogin = on })}},
			ui.FormRow{DetailStyle: settingsDetail, Icon: lucide.Eraser, Title: locales.ClearQuery(cx), Detail: locales.ClearQueryDetail(cx),
				Control: ui.Switch{Checked: func() bool { return s.Get().General.ClearQuery }, Label: locales.ClearQuery(cx), TestID: "clear-query",
					OnChange: update(s, func(c *config.Config, on bool) { c.General.ClearQuery = on })}},
		}},
	}
}

func appearancePage(cx *core.Scope, s *Settings, _ SettingsDeps) []core.Node {
	themes := []ui.Option[string]{{Value: "system", Label: locales.ThemeSystem(cx)}, {Value: "light", Label: locales.ThemeLight(cx)},
		{Value: "dark", Label: locales.ThemeDark(cx)}}
	backdrops := []ui.Option[string]{{Value: "mica", Label: locales.BackdropMica(cx)}, {Value: "acrylic", Label: locales.BackdropAcrylic(cx)},
		{Value: "none", Label: locales.BackdropNone(cx)}}
	return []core.Node{
		ui.FormSection{Children: []core.Node{
			ui.FormRow{DetailStyle: settingsDetail, Icon: lucide.SunMoon, Title: locales.ThemeTitle(cx), Detail: locales.ThemeDetail(cx),
				Control: settingsSelect(ui.Select[string]{Options: themes, Value: func() string { return s.Get().Appearance.Theme }, Label: locales.ThemeTitle(cx),
					TestID: "theme", OnChange: update(s, func(c *config.Config, v string) { c.Appearance.Theme = v }), Style: core.Style{Width: core.Pt(180)}})},
			ui.FormRow{DetailStyle: settingsDetail, Icon: lucide.Layers, Title: locales.BackdropTitle(cx), Detail: locales.BackdropDetail(cx),
				Control: settingsSelect(ui.Select[string]{Options: backdrops, Value: func() string { return s.Get().Appearance.Backdrop }, Label: locales.BackdropTitle(cx),
					TestID: "backdrop", OnChange: update(s, func(c *config.Config, v string) { c.Appearance.Backdrop = v }), Style: core.Style{Width: core.Pt(180)}})},
		}},
	}
}

func searchPage(cx *core.Scope, s *Settings, deps SettingsDeps) []core.Node {
	number := func(get func(config.Config) int, set func(*config.Config, int), lo, hi, step int, id, label string) core.Node {
		return settingsNumber(ui.NumberInput{Value: func() float64 { return float64(get(s.Get())) }, Min: float64(lo), Max: float64(hi), Step: float64(step),
			OnChange: func(v float64) { s.Update(func(c *config.Config) { set(c, int(v)) }) },
			Label:    label, TestID: id, Style: core.Style{Width: core.Pt(120)}})
	}
	return []core.Node{
		ui.FormSection{Children: []core.Node{
			ui.FormRow{DetailStyle: settingsDetail, Icon: lucide.Rows3, Title: locales.VisibleResults(cx), Detail: locales.VisibleResultsDetail(cx),
				Control: number(func(c config.Config) int { return c.Search.VisibleResults }, func(c *config.Config, v int) { c.Search.VisibleResults = v },
					config.MinVisibleResults, config.MaxVisibleResults, 1, "visible-results", locales.VisibleResults(cx))},
			ui.FormRow{DetailStyle: settingsDetail, Icon: lucide.ListOrdered, Title: locales.MaxResults(cx), Detail: locales.MaxResultsDetail(cx),
				Control: number(func(c config.Config) int { return c.Search.MaxResults }, func(c *config.Config, v int) { c.Search.MaxResults = v },
					config.MinMaxResults, config.MaxMaxResults, 5, "max-results", locales.MaxResults(cx))},
			ui.FormRow{DetailStyle: settingsDetail, Icon: lucide.Globe, Title: locales.InternetShortcuts(cx), Detail: locales.InternetShortcutsDetail(cx),
				Control: ui.Switch{Checked: func() bool { return s.Get().Search.InternetShortcuts }, Label: locales.InternetShortcuts(cx), TestID: "internet-shortcuts",
					OnChange: update(s, func(c *config.Config, on bool) { c.Search.InternetShortcuts = on })}},
		}},
		ui.FormSection{Children: []core.Node{
			ui.FormRow{DetailStyle: settingsDetail, Icon: lucide.FolderSearch, Title: locales.ProgramIndex(cx), TestID: "row-index",
				DetailFunc: func() string { return locales.ProgramIndexDetail(cx, len(deps.Catalog.Programs())) },
				Control:    ui.Button{Text: locales.Rescan(cx), Icon: lucide.RefreshCw, OnPress: deps.Catalog.Reload, TestID: "rescan"}},
		}},
	}
}

func aboutPage(cx *core.Scope, s *Settings, _ SettingsDeps) []core.Node {
	info := core.App()
	version := info.Version
	if info.Development {
		version += " (dev)"
	}
	link := func(icon func() *core.SVG, text func(*core.Scope) string, name, url string) core.Node {
		return ui.FormRow{DetailStyle: settingsDetail, Icon: icon, Title: text(cx),
			Control: linkButton(name, url)}
	}
	path := s.Path()
	return []core.Node{
		ui.FormSection{Children: []core.Node{
			ui.FormRow{DetailStyle: settingsDetail, Icon: lucide.Info, Title: locales.VersionTitle(cx), Detail: locales.AppName(cx) + " " + version},
			ui.FormRow{DetailStyle: settingsDetail, Icon: lucide.FileCog, Title: locales.SettingsFile(cx), Detail: path, TestID: "row-settings-file",
				Control: core.HStack(core.Style{Gap: 8},
					ui.Button{Text: locales.OpenFile(cx), TestID: "open-settings-file", Disabled: func() bool { return path == "" },
						OnPress: func() { goRun(path, openPath) }},
					ui.Button{Text: locales.ShowInFolder(cx), Disabled: func() bool { return path == "" },
						OnPress: func() { revealInFolder(cx, path) }},
				)},
		}},
		sectionTitle(locales.CreditsTitle(cx)), ui.FormSection{Children: []core.Node{
			link(lucide.Sparkles, locales.CreditFlow, "Flow Launcher", "https://github.com/Flow-Launcher/Flow.Launcher"),
			link(lucide.Wrench, locales.CreditPowerToys, "PowerToys", "https://github.com/microsoft/PowerToys"),
			link(lucide.Palette, locales.CreditWpf, "WPF", "https://github.com/dotnet/wpf"),
			link(lucide.Boxes, locales.CreditNsgo, "NSGo", "https://github.com/nsgo-dev/nsgo"),
			link(lucide.FileCode, locales.CreditToml, "BurntSushi/toml", "https://github.com/BurntSushi/toml"),
		}},
	}
}

// openSettingsWindow opens the settings, or brings them forward.
func openSettingsWindow(app *core.Scope, s *Settings, deps SettingsDeps) {
	desktop.OpenWindow(app, desktop.WindowOptions{Title: locales.SettingsTitle(app), Width: 880, Height: 620, Key: "settings",
		Material: desktop.WindowMaterialSidebar, Constraints: desktop.WindowConstraints{MinWidth: 640, MinHeight: 420}},
		func(cx *core.Scope) core.Node { return SettingsView(cx, s, deps) })
}
