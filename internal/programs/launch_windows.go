//go:build windows

package programs

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	shell32           = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW = shell32.NewProc("ShellExecuteW")
)

const swShowNormal = 1

// Launch opens path as Explorer would on a double click: it starts a
// shortcut's target, opens a .url in the browser and runs an executable.
// It may block briefly, so call it off the UI's goroutine.
func Launch(path string) error {
	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	r, _, _ := procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)), 0, 0, swShowNormal)
	// ShellExecuteW returns a value above 32 on success.
	if r <= 32 {
		return fmt.Errorf("ShellExecuteW %q: error %d", path, r)
	}
	return nil
}
