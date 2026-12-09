//go:build !windows

// Package traypin shows the app's notification-area icon on the taskbar
// rather than in the overflow; only Windows 11 hides new icons there.
package traypin

// Pin does nothing outside Windows.
func Pin(exe string) (found, pinned bool, err error) { return false, false, nil }
