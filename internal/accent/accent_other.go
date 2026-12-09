//go:build !windows

// Package accent reads the Windows accent color's shades; elsewhere it
// has Windows 11's default.
package accent

// Shades are the accent's two shades as 0xRRGGBB.
type Shades struct{ Dark1, Light2 uint32 }

// Default is Windows 11's default blue, which WinUI falls back to.
var Default = Shades{Dark1: 0x005fb8, Light2: 0x60cdff}

// Read returns Default.
func Read() Shades { return Default }
