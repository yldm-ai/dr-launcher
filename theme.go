package main

import (
	"github.com/nsgo-dev/nsgo/core"

	"dr-launcher/internal/accent"
)

// Theme holds the launcher's colors and fonts: those PowerToys Run
// (https://github.com/microsoft/PowerToys) draws with, the WPF Fluent
// theme's (https://github.com/dotnet/wpf, PresentationFramework.Fluent)
// light and dark values, named after their resources. Every method reads
// the appearance, so a StyleFunc that calls one follows the system
// switching between light and dark.
type Theme struct{ cx *core.Scope }

// ThemeOf returns the theme for cx.
func ThemeOf(cx *core.Scope) Theme { return Theme{cx} }

// shades is the system accent, read again each time the launcher shows.
var shades = accent.Read()

// argb is a color written as XAML writes it, #AARRGGBB.
func argb(v uint32) core.Color { return core.RGBA(v&0xffffff, float32(v>>24)/255) }

func (t Theme) pick(light, dark uint32) core.Color {
	if t.cx.Dark() {
		return argb(dark)
	}
	return argb(light)
}

// Background is nothing over Mica, which shows through as it does
// behind PowerToys Run on Windows 11; without a backdrop, the solid color
// PowerToys Run sets on Windows 10.
func (t Theme) Background() core.Color {
	if t.cx.Env().WindowMaterial() != core.WindowMaterialNone {
		return core.Transparent
	}
	return t.pick(0xfffafafa, 0xff202020)
}

// Text is TextFillColorPrimary.
func (t Theme) Text() core.Color { return t.pick(0xe4000000, 0xffffffff) }

// Placeholder is TextControlPlaceholderForeground, TextFillColorSecondary.
func (t Theme) Placeholder() core.Color { return t.pick(0x9e000000, 0xc5ffffff) }

// Subtitle is TextFillColorPrimary at the 0.6 opacity of a result's path.
func (t Theme) Subtitle() core.Color {
	if t.cx.Dark() {
		return core.RGBA(0xffffff, 0.6)
	}
	return core.RGBA(0x000000, 0.6*0xe4/255.0)
}

// Divider is DividerStrokeColorDefault.
func (t Theme) Divider() core.Color { return t.pick(0x0f000000, 0x15ffffff) }

// Hover is SubtleFillColorTertiary, under a result the pointer is on.
func (t Theme) Hover() core.Color { return t.pick(0x06000000, 0x0affffff) }

// Selected is ControlAltFillColorQuarternary, under the selected result.
func (t Theme) Selected() core.Color { return t.pick(0x18000000, 0x12ffffff) }

// ButtonHover is SubtleFillColorSecondary, under a context button the
// pointer is on, and ButtonBorder KeyboardFocusBorderColor, around it.
func (t Theme) ButtonHover() core.Color  { return t.pick(0x09000000, 0x0fffffff) }
func (t Theme) ButtonBorder() core.Color { return t.pick(0xbe000000, 0x87ffffff) }

// TextSecondary is TextFillColorSecondary, a context button's glyph
// under the pointer.
func (t Theme) TextSecondary() core.Color { return t.pick(0x9e000000, 0xc5ffffff) }

// Disabled is TextFillColorDisabled, a menu item that cannot be chosen.
func (t Theme) Disabled() core.Color { return t.pick(0x5c000000, 0x5dffffff) }

// Pill is ListViewItemPillFillBrush, the selected result's indicator: the
// accent's Dark1 shade in light mode, its Light2 in dark.
func (t Theme) Pill() core.Color {
	if t.cx.Dark() {
		return core.RGB(shades.Light2)
	}
	return core.RGB(shades.Dark1)
}

const (
	// fontText is WPF's UI font, with the font Windows uses for Chinese
	// after it.
	fontText = "Segoe UI, Microsoft YaHei UI"
	// fontSymbols is the icon font PowerToys Run draws its glyphs with.
	fontSymbols = "Segoe Fluent Icons, Segoe MDL2 Assets"
)

// Glyphs of Segoe Fluent Icons that PowerToys Run shows.
const (
	glyphSearch    = "\ue094"
	glyphAdmin     = "\ue7ef"
	glyphOtherUser = "\ue7ee"
	glyphFolder    = "\ue838"
	glyphConsole   = "\ue756"
	// glyphApp (AppIconDefault) and glyphGlobe stand in for a program's
	// icon until it is read, or when it has none.
	glyphApp   = "\uecaa"
	glyphGlobe = "\ue774"
)
