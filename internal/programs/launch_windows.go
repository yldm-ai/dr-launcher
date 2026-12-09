//go:build windows

package programs

import (
	"fmt"
	"path/filepath"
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
func Launch(path string) error { return shellExecute("open", path, "") }

// LaunchAsAdministrator starts path elevated, after the UAC prompt.
func LaunchAsAdministrator(path string) error { return shellExecute("runas", path, "") }

// LaunchAsUser starts path as another account, which Windows asks for.
func LaunchAsUser(path string) error { return shellExecute("runasuser", path, "") }

// OpenConsole opens a command prompt in the folder that holds path.
func OpenConsole(path string) error { return shellExecute("open", "cmd.exe", filepath.Dir(path)) }

func shellExecute(verb, file, dir string) error {
	v, err := syscall.UTF16PtrFromString(verb)
	if err != nil {
		return err
	}
	f, err := syscall.UTF16PtrFromString(file)
	if err != nil {
		return err
	}
	var d *uint16
	if dir != "" {
		if d, err = syscall.UTF16PtrFromString(dir); err != nil {
			return err
		}
	}
	r, _, _ := procShellExecuteW.Call(0, uintptr(unsafe.Pointer(v)), uintptr(unsafe.Pointer(f)), 0,
		uintptr(unsafe.Pointer(d)), swShowNormal)
	// ShellExecuteW returns a value above 32 on success.
	if r <= 32 {
		return fmt.Errorf("ShellExecuteW %s %q: error %d", verb, file, r)
	}
	return nil
}
