//go:build windows

// Package accent reads the Windows accent color's shades, which Fluent
// controls draw their accent with: SystemAccentColorDark1 in light mode,
// SystemAccentColorLight2 in dark.
package accent

import "golang.org/x/sys/windows/registry"

// Shades are the accent's two shades as 0xRRGGBB.
type Shades struct{ Dark1, Light2 uint32 }

// Default is Windows 11's default blue, which WinUI falls back to.
var Default = Shades{Dark1: 0x005fb8, Light2: 0x60cdff}

// Read returns the user's accent shades, Default when Windows has none.
// AccentPalette holds eight RGBA colors from lightest to darkest: Light3,
// Light2, Light1, the accent, Dark1, Dark2, Dark3 and one more.
func Read() Shades {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Explorer\Accent`, registry.QUERY_VALUE)
	if err != nil {
		return Default
	}
	defer k.Close()
	p, _, err := k.GetBinaryValue("AccentPalette")
	if err != nil {
		return Default
	}
	return FromPalette(p)
}

// FromPalette picks the shades out of an AccentPalette value.
func FromPalette(p []byte) Shades {
	if len(p) < 32 {
		return Default
	}
	rgb := func(i int) uint32 { return uint32(p[4*i])<<16 | uint32(p[4*i+1])<<8 | uint32(p[4*i+2]) }
	return Shades{Dark1: rgb(4), Light2: rgb(1)}
}
