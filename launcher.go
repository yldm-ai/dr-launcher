package main

import (
	"log"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"

	"dr-launcher/internal/accent"
	"dr-launcher/internal/config"
	"dr-launcher/internal/programs"
	"dr-launcher/locales"
)

// The launcher's measurements, in points, are PowerToys Run's
// (src/modules/launcher/PowerLauncher in https://github.com/microsoft/PowerToys:
// MainWindow.xaml, LauncherControl.xaml, ResultList.xaml, Styles/Styles.xaml).
const (
	// WindowWidth is the launcher's width, fixed from the first show on so
	// the window never resizes sideways as results come and go or the
	// pointer reveals a row's buttons. It is 1.2 times the 444 the window
	// used to fit to with a few results, narrower than MainWindow's 640.
	WindowWidth = 532
	// SearchBoxHeight is LauncherControl's: its 32 high row inside 12
	// above and below. The search box's border adds 4 above and 3 below.
	SearchBoxHeight = 56
	// rowPitch is a result's ListViewItem: a 44 high grid inside 4 of
	// padding and a 1 border on each side, then 2 below.
	rowPitch = 56
	// listTop is the space above the first result.
	listTop = 12
)

// listMaxHeight is ResultsViewModel.MaxHeight for visible results before
// the list scrolls (search.visible_results, PowerToys Run's
// MaximumNumberOfResults, 4 by default).
func listMaxHeight(visible int) core.Points { return core.Points(visible*rowPitch + 16) }

// launcherMaxHeight is the panel's height at its tallest: the search box
// in its border, the divider and the longest list the settings allow.
var launcherMaxHeight = 4 + SearchBoxHeight + 3 + 1 + listMaxHeight(config.MaxVisibleResults)

// material is the backdrop the settings name.
func material(backdrop string) core.WindowMaterial {
	switch backdrop {
	case "acrylic":
		return core.WindowMaterialAcrylic
	case "none":
		return core.WindowMaterialNone
	}
	return core.WindowMaterialMica
}

// searchable is the programs the settings let the launcher list.
func searchable(progs []programs.Program, c config.Config) []programs.Program {
	if c.Search.InternetShortcuts {
		return progs
	}
	var out []programs.Program
	for _, p := range progs {
		if p.Ext != "url" {
			out = append(out, p)
		}
	}
	return out
}

// These start programs; tests replace them.
var (
	launchProgram  = programs.Launch
	launchAsAdmin  = programs.LaunchAsAdministrator
	launchAsUser   = programs.LaunchAsUser
	openConsole    = programs.OpenConsole
	revealInFolder = func(cx *core.Scope, path string) {
		desktop.RevealFile(cx, path, func(err error) { logIfErr(path, err) })
	}
)

func logIfErr(what string, err error) {
	if err != nil {
		log.Printf("%s: %v", what, err)
	}
}

// action is one of the buttons a selected or hovered result shows, the
// Program plugin's context menu: PowerToys Run's glyph, key and label.
type action struct {
	id       string
	glyph    string
	key      string
	label    func(cx *core.Scope, shortcut string) string
	appsOnly bool // not for Internet shortcuts
	run      func(cx *core.Scope, path string)
}

var actions = []action{
	{"admin", glyphAdmin, "ctrl+shift+enter", locales.RunAsAdministrator, true,
		func(cx *core.Scope, path string) { goRun(path, launchAsAdmin) }},
	{"user", glyphOtherUser, "ctrl+shift+u", locales.RunAsUser, true,
		func(cx *core.Scope, path string) { goRun(path, launchAsUser) }},
	{"folder", glyphFolder, "ctrl+shift+e", locales.OpenContainingFolder, false,
		func(cx *core.Scope, path string) { revealInFolder(cx, path) }},
	{"console", glyphConsole, "ctrl+shift+c", locales.OpenInConsole, false,
		func(cx *core.Scope, path string) { goRun(path, openConsole) }},
}

// goRun runs start off the UI's goroutine, as ShellExecute may block.
func goRun(path string, start func(string) error) {
	go func() { logIfErr(path, start(path)) }()
}

// offers reports whether a program has the button a. A packaged app has
// none: it has no file to show in a folder or a console, and whether it
// may run elevated or as another user is up to its package.
func offers(p programs.Program, a action) bool {
	switch {
	case p.IsPackaged():
		return false
	case p.Ext == "url":
		return !a.appsOnly
	}
	return true
}

// actionsFor lists the buttons for a program.
func actionsFor(p programs.Program) []action {
	var as []action
	for _, a := range actions {
		if offers(p, a) {
			as = append(as, a)
		}
	}
	return as
}

// Launcher is the search box and its results, laid out and colored as
// PowerToys Run. Up and Down move the selection, Enter starts the selected
// program, the context buttons' keys run them, and Escape hides the
// launcher.
func Launcher(cx *core.Scope, catalog *Catalog, icons *Icons, settings func() config.Config) core.Node {
	win := desktop.CurrentWindow(cx)
	roundWindow(cx)
	th := ThemeOf(cx)
	query := core.NewSignal(cx, "")
	selected := core.NewSignal(cx, 0)
	hovered := core.NewSignal(cx, -1)
	hits := core.NewSignalFunc[[]programs.Hit](cx, nil, func(a, b []programs.Hit) bool { return false })
	input := &core.Ref{}
	list := &core.Ref{}
	var scrollY core.Points

	cx.Effect(func() {
		c := settings()
		hs := programs.Search(searchable(catalog.Programs(), c), query.Get(), c.Search.MaxResults)
		hits.Set(hs)
		selected.Set(0)
		paths := make([]string, len(hs))
		for i, h := range hs {
			paths[i] = h.Path
		}
		icons.Request(paths)
	})

	// Each time the launcher shows, start from an empty, focused box and
	// pick up programs installed and accent colors chosen since.
	cx.Effect(func() {
		if win.Visible() {
			if core.Untracked(cx, settings).General.ClearQuery {
				query.Set("")
			}
			input.Focus()
			catalog.Reload()
			shades = accent.Read()
		}
	})

	cx.Effect(func() { cx.SetWindowMaterial(material(settings().Appearance.Backdrop)) })
	maxHeight := func() core.Points { return listMaxHeight(settings().Search.VisibleResults) }

	// Keep the selected result in view, as the list's ScrollIntoView does.
	cx.Effect(func() {
		i := selected.Get()
		view := maxHeight()
		top := core.Points(listTop + i*rowPitch)
		off := scrollY
		switch {
		case i == 0:
			off = 0
		case top < off:
			off = top
		case top+rowPitch > off+view:
			off = top + rowPitch - view
		}
		if off != scrollY {
			scrollY = off
			list.ScrollTo(core.Point{Y: off}, false)
		}
	})

	current := func() (programs.Hit, bool) {
		hs, i := hits.Get(), selected.Get()
		if i < 0 || i >= len(hs) {
			return programs.Hit{}, false
		}
		return hs[i], true
	}
	open := func() {
		if h, ok := current(); ok {
			win.Hide()
			goRun(h.Path, launchProgram)
		}
	}
	runAction := func(a action, h programs.Hit) {
		win.Hide()
		a.run(cx, h.Path)
	}
	move := func(by int) {
		if n := len(hits.Get()); n > 0 {
			selected.Set(((selected.Get()+by)%n + n) % n)
		}
	}
	always := core.KeyOptions{When: core.KeyAlways}
	repeat := core.KeyOptions{When: core.KeyAlways, Repeat: true}
	cx.OnKeyWith("down", repeat, func() { move(1) })
	cx.OnKeyWith("up", repeat, func() { move(-1) })
	cx.OnKeyWith("enter", always, open)
	cx.OnKeyWith("escape", always, win.Hide)
	for _, a := range actions {
		cx.OnKeyWith(a.key, always, func() {
			if h, ok := current(); ok && offers(h.Program, a) {
				runAction(a, h)
			}
		})
	}

	return core.View{
		TestID: "launcher",
		StyleFunc: func() core.Style {
			// A fixed width, not the content's: the panel fits its content,
			// and a width that followed it would resize the window.
			return core.Style{Width: core.Pt(WindowWidth), Background: th.Background(), Color: th.Text(), FontFamily: fontText}
		},
		Children: []core.Node{
			searchBox(cx, th, query, input),
			core.Show{
				When: func() bool { return len(hits.Get()) > 0 },
				Then: func(cx *core.Scope) core.Node {
					return core.Group{
						core.View{StyleFunc: func() core.Style {
							return core.Style{Height: core.Pt(1), Background: th.Divider()}
						}},
						core.Scroll{Ref: list, NoShrink: true, TestID: "results",
							StyleFunc: func() core.Style { return core.Style{MaxHeight: core.Pt(maxHeight())} },
							OnScroll:  func(e core.ScrollEvent) { scrollY = e.Offset.Y },
							Children: []core.Node{core.View{Style: core.Style{Padding: core.Edges{Top: listTop, Right: 12, Left: 12}},
								Children: []core.Node{
									core.Each(hits.Get, func(h programs.Hit) string { return h.Path },
										func(cx *core.Scope, hit func() programs.Hit, index func() int) core.Node {
											return resultRow(cx, th, icons, hit,
												func() bool { return selected.Get() == index() },
												func() bool { return selected.Get() == index() || hovered.Get() == index() },
												func(over bool) {
													if over {
														hovered.Set(index())
													} else if hovered.Get() == index() {
														hovered.Set(-1)
													}
												},
												func() { selected.Set(index()); open() },
												func(a action) { runAction(a, hit()) })
										}),
								}}}},
					}
				},
			},
		},
	}
}

// searchBox is the magnifier and the query field: LauncherControl inside
// its border.
func searchBox(cx *core.Scope, th Theme, query *core.Signal[string], input *core.Ref) core.Node {
	// An input method's composition is not in the field's value until it
	// commits, so the placeholder would show under it; it goes while one
	// composes, as it does in Windows' own fields.
	// NSGo reports IMM32's compositions; TSF's, as PIME's, come from the
	// window's thread (watchComposition).
	composing, tsfComposing := core.NewSignal(cx, false), core.NewSignal(cx, false)
	watchComposition(cx, tsfComposing.Set)
	return core.View{Style: core.Style{Padding: core.Edges{Top: 4 + 12, Right: 12 + 8, Bottom: 3 + 12, Left: 12 + 8}},
		Children: []core.Node{
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, MinHeight: core.Pt(32)}, Children: []core.Node{
				core.View{Style: core.Style{Width: core.Pt(38), Height: core.Pt(32), FlexShrink: core.NoShrink}, Children: []core.Node{
					core.Text{Content: glyphSearch, StyleFunc: func() core.Style {
						return core.Style{Position: core.Absolute, Left: core.Pt(10), Top: core.Pt(7),
							FontFamily: fontSymbols, FontSize: 20, LineHeight: 20, Color: th.Placeholder()}
					}},
				}},
				base.Input{Ref: input, Value: query.Get, OnChange: query.Set, AutoFocus: true, TestID: "query",
					OnCompositionChange: func(c core.Composition) { composing.Set(c.Composing && c.Text != "") },
					PlaceholderFunc: func() string {
						if composing.Get() || tsfComposing.Get() {
							return ""
						}
						return locales.SearchPlaceholder(cx)
					},
					StyleFunc: func() core.Style {
						return core.Style{FlexGrow: 1, FontFamily: fontText, FontSize: 16, Color: th.Text(),
							Padding: core.Edges{Left: 5}, PlaceholderColor: th.Placeholder(), CaretColor: th.Text(),
							Background: core.Transparent, BorderWidth: 0}
					}},
			}},
		}}
}

// resultRow is one program as a ListViewItem: its icon in a 48 wide
// column, its name with the matched characters semibold over its kind,
// and, selected or under the pointer, its context buttons; selected, a
// fill and the accent pill at its leading edge.
func resultRow(cx *core.Scope, th Theme, icons *Icons, hit func() programs.Hit, isSelected, active func() bool,
	onHover func(bool), onPress func(), onAction func(action)) core.Node {
	hover := core.NewSignal(cx, false)
	name := core.Untracked(cx, hit).Name
	return core.View{
		TestID:       "result-" + name,
		OnPress:      func(core.PressEvent) { onPress() },
		OnMouseEnter: func(core.MouseEvent) { hover.Set(true); onHover(true) },
		OnMouseLeave: func(core.MouseEvent) { hover.Set(false); onHover(false) },
		StyleFunc: func() core.Style {
			s := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Height: core.Pt(rowPitch - 2),
				Margin: core.Edges{Bottom: 2}, Padding: core.All(1 + 4), CornerRadius: 4}
			switch {
			case isSelected():
				s.Background = th.Selected()
			case hover.Get():
				s.Background = th.Hover()
			}
			return s
		},
		Children: []core.Node{
			// ActiveRectangle.
			core.View{StyleFunc: func() core.Style {
				s := core.Style{Position: core.Absolute, Left: core.Pt(1), Top: core.Pt((rowPitch - 2 - 24) / 2),
					Width: core.Pt(3), Height: core.Pt(24), CornerRadius: 2}
				if isSelected() {
					s.Background = th.Pill()
				}
				return s
			}},
			core.View{Style: core.Style{Width: core.Pt(48), Height: core.Pt(44), FlexShrink: core.NoShrink}, Children: []core.Node{
				programIcon(th, icons, hit),
			}},
			// MinWidth 0 lets a long name shrink to an ellipsis beside the
			// buttons instead of widening the row.
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), JustifyContent: core.JustifyCenter}, Children: []core.Node{
				core.Text{MaxLines: 1, SpansFunc: func() []core.Span { return highlight(hit()) },
					StyleFunc: func() core.Style { return core.Style{FontSize: 16, Color: th.Text()} }},
				core.Text{MaxLines: 1, TestID: "subtitle-" + name, ContentFunc: func() string {
					if hit().Ext == "url" {
						return locales.InternetShortcut(cx)
					}
					return locales.Application(cx)
				}, StyleFunc: func() core.Style { return core.Style{FontSize: 12, Color: th.Subtitle()} }},
			}},
			core.Show{When: active, Then: func(cx *core.Scope) core.Node {
				return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, FlexShrink: core.NoShrink},
					Children: []core.Node{
						core.Each(func() []action { return actionsFor(hit().Program) }, func(a action) string { return a.id },
							func(cx *core.Scope, a func() action, _ func() int) core.Node {
								return contextButton(cx, th, name, core.Untracked(cx, a), onAction)
							}),
					}}
			}},
		},
	}
}

// contextButton is a SubtleButtonStyle button in a
// CommandButtonListViewItemContainerStyle item: 42 square inside a 1
// border, which the pointer lights up.
func contextButton(cx *core.Scope, th Theme, name string, a action, onAction func(action)) core.Node {
	hover := core.NewSignal(cx, false)
	return core.View{
		TestID:       a.id + "-" + name,
		NoFocus:      true,
		OnPress:      func(core.PressEvent) { onAction(a) },
		OnMouseEnter: func(core.MouseEvent) { hover.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { hover.Set(false) },
		Tooltip: base.Tooltip{Placement: core.PlaceBottom, Children: []core.Node{
			core.Text{ContentFunc: func() string { return a.label(cx, cx.KeyLabel(a.key)) },
				Style: core.Style{FontSize: 12}},
		}},
		StyleFunc: func() core.Style {
			s := core.Style{Width: core.Pt(44), Height: core.Pt(44), Margin: core.Edges{Left: 1, Right: 1},
				BorderWidth: 1, BorderColor: core.Transparent, CornerRadius: 4,
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}
			if hover.Get() {
				s.BorderColor, s.Background = th.ButtonBorder(), th.ButtonHover()
			}
			return s
		},
		Children: []core.Node{
			core.Text{Content: a.glyph, StyleFunc: func() core.Style {
				c := th.Text()
				if hover.Get() {
					c = th.TextSecondary()
				}
				return core.Style{FontFamily: fontSymbols, FontSize: 14, LineHeight: 14, Color: c}
			}},
		},
	}
}

// programIcon is the program's own icon, 24 high, where Image AppIcon
// sits; a glyph until it is read, or when it has none.
func programIcon(th Theme, icons *Icons, hit func() programs.Hit) core.Node {
	name := hit().Name
	// Centered in the column widened 6 to the left, and 2 up.
	at := core.Style{Position: core.Absolute, Left: core.Pt(9), Top: core.Pt(9), Width: core.Pt(24), Height: core.Pt(24),
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}
	return core.Show{
		When: func() bool { return icons.Get(hit().Path) != nil },
		Then: func(cx *core.Scope) core.Node {
			return core.Image{
				SourceFunc: func() core.ImageSource {
					return core.ImageSource{Pixels: icons.Get(hit().Path), Size: core.Size{Width: 24, Height: 24}}
				},
				Style:  at,
				TestID: "icon-" + name,
			}
		},
		Else: func(cx *core.Scope) core.Node {
			return core.View{Style: at, Children: []core.Node{
				core.Text{TestID: "glyph-" + name, ContentFunc: func() string {
					if hit().Ext == "url" {
						return glyphGlobe
					}
					return glyphApp
				}, StyleFunc: func() core.Style {
					return core.Style{FontFamily: fontSymbols, FontSize: 20, LineHeight: 20, Color: th.Placeholder()}
				}},
			}}
		},
	}
}

// highlight splits the program's name into spans, the matched runes
// semibold, as PowerToys Run's HighlightTextConverter does.
func highlight(h programs.Hit) []core.Span {
	matched := make(map[int]bool, len(h.Indices))
	for _, i := range h.Indices {
		matched[i] = true
	}
	var spans []core.Span
	var run []rune
	on := false
	flush := func() {
		if len(run) == 0 {
			return
		}
		s := core.Span{Content: string(run)}
		if on {
			s.Style = core.Style{FontWeight: core.FontWeightSemibold}
		}
		spans = append(spans, s)
		run = run[:0]
	}
	for i, r := range []rune(h.Name) {
		if matched[i] != on {
			flush()
			on = matched[i]
		}
		run = append(run, r)
	}
	flush()
	return spans
}
