package main

import (
	"log"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"dr-launcher/internal/programs"
	"dr-launcher/locales"
)

// MaxResults is how many programs the launcher lists.
const MaxResults = 8

// launchProgram starts a program; tests replace it.
var launchProgram = programs.Launch

// Launcher is the search box and its results, in the Fluent style of
// Windows 11. Up and Down move the selection, Enter starts the selected
// program, Ctrl+Enter shows it in Explorer, and Escape hides the
// launcher, as in Flow Launcher.
func Launcher(cx *core.Scope, catalog *Catalog, icons *Icons) core.Node {
	win := desktop.CurrentWindow(cx)
	fl := FluentOf(cx)
	query := core.NewSignal(cx, "")
	selected := core.NewSignal(cx, 0)
	hits := core.NewSignalFunc[[]programs.Hit](cx, nil, func(a, b []programs.Hit) bool { return false })
	input := &core.Ref{}

	cx.Effect(func() {
		hs := programs.Search(catalog.Programs(), query.Get(), MaxResults)
		hits.Set(hs)
		selected.Set(0)
		paths := make([]string, len(hs))
		for i, h := range hs {
			paths[i] = h.Path
		}
		icons.Request(paths)
	})

	// Each time the launcher shows, start from an empty, focused box and
	// pick up programs installed since the last scan.
	cx.Effect(func() {
		if win.Visible() {
			query.Set("")
			input.Focus()
			catalog.Reload()
		}
	})

	open := func(reveal bool) {
		hs := hits.Get()
		i := selected.Get()
		if i < 0 || i >= len(hs) {
			return
		}
		path := hs[i].Path
		win.Hide()
		if reveal {
			desktop.RevealFile(cx, path, func(err error) {
				if err != nil {
					log.Printf("reveal %s: %v", path, err)
				}
			})
			return
		}
		go func() {
			if err := launchProgram(path); err != nil {
				log.Print(err)
			}
		}()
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
	cx.OnKeyWith("enter", always, func() { open(false) })
	cx.OnKeyWith("ctrl+enter", always, func() { open(true) })
	cx.OnKeyWith("escape", always, win.Hide)

	hasResults := func() bool { return len(hits.Get()) > 0 }
	noResults := func() bool { return query.Get() != "" && len(hits.Get()) == 0 }

	return core.View{
		StyleFunc: func() core.Style {
			return core.Style{Width: core.Pct(100), Background: fl.Surface(), Color: fl.Text(), FontFamily: fontText}
		},
		Children: []core.Node{
			searchBar(cx, fl, query, input),
			core.Show{
				When: func() bool { return hasResults() || noResults() },
				Then: func(cx *core.Scope) core.Node { return divider(fl) },
			},
			core.Show{
				When: noResults,
				Then: func(cx *core.Scope) core.Node {
					return core.Text{ContentFunc: func() string { return locales.NoResults(cx) }, TestID: "no-results",
						StyleFunc: func() core.Style {
							return core.Style{Padding: core.Symmetric(18, 20), FontSize: 14, Color: fl.TextSecondary()}
						}}
				},
			},
			core.Show{
				When: hasResults,
				Then: func(cx *core.Scope) core.Node {
					return core.Group{
						core.View{Style: core.Style{Padding: core.All(6), Gap: 2}, Children: []core.Node{
							core.Each(hits.Get, func(h programs.Hit) string { return h.Path },
								func(cx *core.Scope, hit func() programs.Hit, index func() int) core.Node {
									return resultRow(cx, fl, icons, hit, func() bool { return selected.Get() == index() },
										func() { selected.Set(index()); open(false) })
								}),
						}},
						divider(fl),
						footer(cx, fl),
					}
				},
			},
		},
	}
}

// searchBar is the magnifier and the query field, in Fluent's display
// type.
func searchBar(cx *core.Scope, fl Fluent, query *core.Signal[string], input *core.Ref) core.Node {
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 14,
		Height: core.Pt(60), Padding: core.Symmetric(0, 20)}, Children: []core.Node{
		core.Icon{SVG: lucide.Search(), StyleFunc: func() core.Style {
			return core.Style{Width: core.Pt(20), Height: core.Pt(20), Color: fl.TextSecondary()}
		}},
		base.Input{Ref: input, Value: query.Get, OnChange: query.Set, AutoFocus: true, TestID: "query",
			PlaceholderFunc: func() string { return locales.SearchPlaceholder(cx) },
			StyleFunc: func() core.Style {
				return core.Style{FlexGrow: 1, FontFamily: fontDisplay, FontSize: 22, Color: fl.Text(),
					PlaceholderColor: fl.TextTertiary(), CaretColor: fl.Accent(), Background: core.Transparent}
			}},
	}}
}

func divider(fl Fluent) core.Node {
	return core.View{StyleFunc: func() core.Style {
		return core.Style{Height: core.Pt(1), Background: fl.Divider()}
	}}
}

// resultRow shows one program as a Windows 11 list item: its icon, its
// name with the characters the query matched in the accent color, and its
// path; selected, a subtle fill and an accent pill at its leading edge.
func resultRow(cx *core.Scope, fl Fluent, icons *Icons, hit func() programs.Hit, isSelected func() bool, onPress func()) core.Node {
	return core.View{
		TestID:  "result-" + core.Untracked(cx, hit).Name,
		OnPress: func(core.PressEvent) { onPress() },
		StyleFunc: func() core.Style {
			s := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12,
				Height: core.Pt(56), Padding: core.Symmetric(0, 12), CornerRadius: 6}
			if isSelected() {
				s.Background = fl.Selected()
			}
			return s
		},
		Children: []core.Node{
			// The selection indicator.
			core.View{StyleFunc: func() core.Style {
				s := core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(18),
					Width: core.Pt(3), Height: core.Pt(20), CornerRadius: 1.5}
				if isSelected() {
					s.Background = fl.Accent()
				}
				return s
			}},
			programIcon(fl, icons, hit),
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 1}, Children: []core.Node{
				core.Text{MaxLines: 1, SpansFunc: func() []core.Span { return highlight(fl, hit()) },
					StyleFunc: func() core.Style { return core.Style{FontSize: 14, LineHeight: 20, Color: fl.Text()} }},
				core.Text{MaxLines: 1, EllipsizeMode: core.EllipsizeMiddle, ContentFunc: func() string { return hit().Path },
					StyleFunc: func() core.Style {
						return core.Style{FontSize: 12, LineHeight: 16, Color: fl.TextSecondary()}
					}},
			}},
		},
	}
}

// programIcon is the program's own icon, or a glyph until it is read or
// when it has none.
func programIcon(fl Fluent, icons *Icons, hit func() programs.Hit) core.Node {
	name := hit().Name
	box := core.Style{Width: core.Pt(32), Height: core.Pt(32), FlexShrink: core.NoShrink,
		AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}
	return core.View{Style: box, Children: []core.Node{
		core.Show{
			When: func() bool { return icons.Get(hit().Path) != nil },
			Then: func(cx *core.Scope) core.Node {
				return core.Image{
					SourceFunc: func() core.ImageSource {
						return core.ImageSource{Pixels: icons.Get(hit().Path), Size: core.Size{Width: 32, Height: 32}}
					},
					Style:  core.Style{Width: core.Pt(32), Height: core.Pt(32)},
					TestID: "icon-" + name,
				}
			},
			Else: func(cx *core.Scope) core.Node {
				return core.Icon{SVGFunc: func() *core.SVG {
					if hit().Ext == "url" {
						return lucide.Globe()
					}
					return lucide.AppWindow()
				}, TestID: "glyph-" + name, StyleFunc: func() core.Style {
					return core.Style{Width: core.Pt(24), Height: core.Pt(24), Color: fl.TextSecondary()}
				}}
			},
		},
	}}
}

// footer lists the keys, as keycaps.
func footer(cx *core.Scope, fl Fluent) core.Node {
	hint := func(key string, label func(*core.Scope) string) core.Node {
		return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: []core.Node{
			core.View{StyleFunc: func() core.Style {
				return core.Style{Padding: core.Symmetric(1, 6), CornerRadius: 4, Background: fl.Keycap(),
					BorderWidth: 1, BorderColor: fl.KeycapStroke()}
			}, Children: []core.Node{
				core.Text{Content: key, StyleFunc: func() core.Style {
					return core.Style{FontSize: 11, LineHeight: 16, Color: fl.TextSecondary()}
				}},
			}},
			core.Text{ContentFunc: func() string { return label(cx) }, StyleFunc: func() core.Style {
				return core.Style{FontSize: 12, LineHeight: 16, Color: fl.TextTertiary()}
			}},
		}}
	}
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 18,
		Height: core.Pt(36), Padding: core.Symmetric(0, 20)}, Children: []core.Node{
		hint("↑↓", locales.HintSelect),
		hint(cx.KeyLabel("enter"), locales.HintOpen),
		hint(cx.KeyLabel("ctrl+enter"), locales.HintOpenFolder),
		hint(cx.KeyLabel("escape"), locales.HintClose),
	}}
}

// highlight splits the program's name into spans, the matched runes in
// the accent color, as Flow Launcher highlights them.
func highlight(fl Fluent, h programs.Hit) []core.Span {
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
			s.Style = core.Style{FontWeight: core.FontWeightSemibold, Color: fl.Accent()}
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
