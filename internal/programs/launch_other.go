//go:build !windows

package programs

import "errors"

var errUnsupported = errors.New("programs: launching is only supported on Windows")

// Launch and the functions below are only implemented on Windows, which
// this launcher targets.
func Launch(path string) error                { return errUnsupported }
func LaunchAsAdministrator(path string) error { return errUnsupported }
func LaunchAsUser(path string) error          { return errUnsupported }
func OpenConsole(path string) error           { return errUnsupported }
