//go:build !windows

package tsf

// Composing is false off Windows.
func Composing() bool { return false }
