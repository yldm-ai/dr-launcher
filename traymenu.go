package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

// menuItem is a row of the tray icon's menu, or a separator.
type menuItem struct {
	id        string
	icon      func() *core.SVG
	label     string
	shortcut  string // keys shown at the row's end
	disabled  bool
	separator bool
	run       func()
}

// TrayMenu is the tray icon's menu, drawn by DR Launcher instead of the
// system's: a WinUI MenuFlyout's rows (14 pt text after a 16 pt icon, 4 pt
// corners, 4 pt from the edges) on the panel's Mica. The pointer or the
// arrow keys pick a row, a press or Enter runs it, and Escape closes the
// menu, as it does losing the focus.
func TrayMenu(cx *core.Scope, items func() []menuItem) core.Node {
	win := desktop.CurrentWindow(cx)
	th := ThemeOf(cx)
	roundWindow(cx)
	focused := core.NewSignal(cx, -1)
	cx.Effect(func() {
		if win.Visible() {
			focused.Set(-1)
		}
	})

	enabled := func(i int, its []menuItem) bool {
		return i >= 0 && i < len(its) && !its[i].separator && !its[i].disabled
	}
	run := func(it menuItem) {
		win.Hide()
		if it.run != nil {
			it.run()
		}
	}
	move := func(by int) {
		its := items()
		for i, n := focused.Get(), 0; n < len(its); n++ {
			i = ((i+by)%len(its) + len(its)) % len(its)
			if enabled(i, its) {
				focused.Set(i)
				return
			}
		}
	}
	always := core.KeyOptions{When: core.KeyAlways}
	repeat := core.KeyOptions{When: core.KeyAlways, Repeat: true}
	cx.OnKeyWith("down", repeat, func() { move(1) })
	cx.OnKeyWith("up", repeat, func() { move(-1) })
	cx.OnKeyWith("escape", always, win.Hide)
	cx.OnKeyWith("enter", always, func() {
		if its := items(); enabled(focused.Get(), its) {
			run(its[focused.Get()])
		}
	})

	return core.View{
		TestID: "tray-menu",
		StyleFunc: func() core.Style {
			return core.Style{MinWidth: core.Pt(220), Padding: core.Symmetric(2, 0), Background: th.Background(),
				Color: th.Text(), FontFamily: fontText}
		},
		Children: []core.Node{
			core.Each(items, func(it menuItem) string { return it.id }, func(cx *core.Scope, item func() menuItem, index func() int) core.Node {
				it := core.Untracked(cx, item)
				if it.separator {
					return core.View{StyleFunc: func() core.Style {
						return core.Style{Height: core.Pt(1), Margin: core.Symmetric(4, 0), Background: th.Divider()}
					}}
				}
				return menuRow(cx, th, it, func() bool { return focused.Get() == index() },
					func(over bool) {
						if over && !it.disabled {
							focused.Set(index())
						} else if !over && focused.Get() == index() {
							focused.Set(-1)
						}
					}, func() { run(it) })
			}),
		},
	}
}

// menuRow is a MenuFlyoutItem: icon, label and shortcut, lit while it
// has the pointer or the keyboard.
func menuRow(cx *core.Scope, th Theme, it menuItem, lit func() bool, onHover func(bool), onPress func()) core.Node {
	color := func() core.Color {
		if it.disabled {
			return th.Disabled()
		}
		return th.Text()
	}
	children := []core.Node{core.View{Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), FlexShrink: core.NoShrink}}}
	if it.icon != nil {
		children[0] = core.Icon{SVG: it.icon(), StyleFunc: func() core.Style {
			return core.Style{Width: core.Pt(16), Height: core.Pt(16), FlexShrink: core.NoShrink, Color: color()}
		}}
	}
	children = append(children, core.Text{Content: it.label, MaxLines: 1, StyleFunc: func() core.Style {
		return core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: 14, Color: color()}
	}})
	if it.shortcut != "" {
		children = append(children, core.Text{Content: cx.KeyLabel(it.shortcut), MaxLines: 1, StyleFunc: func() core.Style {
			return core.Style{FontSize: 12, Margin: core.Edges{Left: 24}, Color: th.TextSecondary()}
		}})
	}
	row := core.View{
		TestID:       "menu-" + it.id,
		NoFocus:      true,
		OnMouseEnter: func(core.MouseEvent) { onHover(true) },
		OnMouseLeave: func(core.MouseEvent) { onHover(false) },
		StyleFunc: func() core.Style {
			s := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, MinHeight: core.Pt(32),
				Margin: core.Symmetric(2, 4), Padding: core.Symmetric(0, 11), CornerRadius: 4}
			if !it.disabled {
				s.Active = &core.Style{Background: th.Hover()}
				if lit() {
					s.Background = th.ButtonHover()
				}
			}
			return s
		},
		Children: children,
	}
	if !it.disabled {
		row.OnPress = func(core.PressEvent) { onPress() }
	}
	return row
}
