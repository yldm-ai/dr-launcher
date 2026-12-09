package main

import "github.com/nsgo-dev/nsgo/core"

// Fluent holds the launcher's colors and type, taken from Fluent 2's
// Windows tokens (https://fluent2.microsoft.design) in their light and
// dark values. Every method reads the appearance, so a StyleFunc that
// calls one follows the system switching between light and dark.
type Fluent struct{ cx *core.Scope }

// FluentOf returns the tokens for cx.
func FluentOf(cx *core.Scope) Fluent { return Fluent{cx} }

func (f Fluent) pick(light, dark core.Color) core.Color {
	if f.cx.Dark() {
		return dark
	}
	return light
}

// Backdrop reports whether the window shows the system's Acrylic behind
// its content, which then stays translucent.
func (f Fluent) Backdrop() bool { return f.cx.Env().WindowMaterial() != core.WindowMaterialNone }

// Surface is the panel's background: a light tint over Acrylic, or
// Fluent's solid layer where Windows draws no backdrop.
func (f Fluent) Surface() core.Color {
	if f.Backdrop() {
		return f.pick(core.RGBA(0xfcfcfc, 0.55), core.RGBA(0x2c2c2c, 0.55))
	}
	return f.pick(core.RGB(0xf9f9f9), core.RGB(0x2b2b2b))
}

// Text is TextFillColorPrimary.
func (f Fluent) Text() core.Color { return f.pick(core.RGBA(0x000000, 0.894), core.RGB(0xffffff)) }

// TextSecondary is TextFillColorSecondary.
func (f Fluent) TextSecondary() core.Color {
	return f.pick(core.RGBA(0x000000, 0.606), core.RGBA(0xffffff, 0.786))
}

// TextTertiary is TextFillColorTertiary.
func (f Fluent) TextTertiary() core.Color {
	return f.pick(core.RGBA(0x000000, 0.446), core.RGBA(0xffffff, 0.544))
}

// Accent is Windows' default accent for text and indicators.
func (f Fluent) Accent() core.Color { return f.pick(core.RGB(0x005fb8), core.RGB(0x60cdff)) }

// Selected fills the selected row, as SubtleFillColorSecondary, a
// little stronger so it reads over Acrylic.
func (f Fluent) Selected() core.Color {
	return f.pick(core.RGBA(0x000000, 0.06), core.RGBA(0xffffff, 0.0837))
}

// Divider is DividerStrokeColorDefault.
func (f Fluent) Divider() core.Color {
	return f.pick(core.RGBA(0x000000, 0.0803), core.RGBA(0xffffff, 0.0837))
}

// Keycap and KeycapStroke draw a key in the shortcut hints, as a card.
func (f Fluent) Keycap() core.Color {
	return f.pick(core.RGBA(0xffffff, 0.7), core.RGBA(0xffffff, 0.0605))
}

func (f Fluent) KeycapStroke() core.Color {
	return f.pick(core.RGBA(0x000000, 0.0578), core.RGBA(0xffffff, 0.093))
}

// Fluent's type ramp on Windows 11.
const (
	fontText    = "Segoe UI Variable Text"
	fontDisplay = "Segoe UI Variable Display"
)
