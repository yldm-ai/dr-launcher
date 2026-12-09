//go:build !windows

package programs

// Packaged lists the packaged apps; there are none outside Windows.
func Packaged() []Program { return nil }
