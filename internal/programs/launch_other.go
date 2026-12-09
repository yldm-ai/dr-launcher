//go:build !windows

package programs

import "errors"

// Launch is only implemented on Windows, which this launcher targets.
func Launch(path string) error { return errors.New("programs: launching is only supported on Windows") }
