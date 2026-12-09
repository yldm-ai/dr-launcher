//go:build !windows

// Package nobeep keeps Windows' RichEdit from beeping; elsewhere there is
// nothing to silence.
package nobeep

// Silence does nothing outside Windows.
func Silence() error { return nil }

// Silenced is always 0 outside Windows.
func Silenced() int64 { return 0 }
