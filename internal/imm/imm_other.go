//go:build !windows

package imm

// Composition returns "" off Windows.
func Composition(hwnd uintptr) string { return "" }
