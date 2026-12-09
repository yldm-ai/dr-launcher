//go:build !windows

package dwm

// Round does nothing off Windows.
func Round(hwnd uintptr) bool { return false }
