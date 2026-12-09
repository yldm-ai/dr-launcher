//go:build windows

// Package traypin shows the app's notification-area icon on the taskbar
// rather than in the overflow, where Windows 11 puts every new icon.
//
// Windows keeps a key per icon under HKCU\Control Panel\NotifyIconSettings,
// naming its executable in ExecutablePath; its IsPromoted value is the
// switch in Settings › Personalization › Taskbar › Other system tray icons,
// and Explorer follows it as it changes. Pin sets it only where it is
// missing, which is before the user ever moved the icon: one dragged back
// to the overflow has IsPromoted 0, which stays.
package traypin

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const settingsKey = `Control Panel\NotifyIconSettings`

// Pin promotes exe's icon unless the user chose where it goes. found is
// false while Windows has not listed the icon yet, as just after it was
// added; pinned is whether this call promoted it.
func Pin(exe string) (found, pinned bool, err error) {
	root, err := registry.OpenKey(registry.CURRENT_USER, settingsKey, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return false, false, err
	}
	defer root.Close()
	names, err := root.ReadSubKeyNames(-1)
	if err != nil {
		return false, false, err
	}
	for _, name := range names {
		k, err := registry.OpenKey(root, name, registry.QUERY_VALUE|registry.SET_VALUE)
		if err != nil {
			continue
		}
		path, _, err := k.GetStringValue("ExecutablePath")
		if err != nil || !SamePath(path, exe) {
			k.Close()
			continue
		}
		found = true
		if _, _, err := k.GetIntegerValue("IsPromoted"); err == registry.ErrNotExist {
			if err := k.SetDWordValue("IsPromoted", 1); err != nil {
				k.Close()
				return true, false, err
			}
			pinned = true
		}
		k.Close()
	}
	return found, pinned, nil
}

// longPath expands 8.3 short names (C:\Users\SUXIAO~1), which a process
// started from such a path reports, to the long ones Windows lists.
func longPath(p string) string {
	in, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return p
	}
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n, err := windows.GetLongPathName(in, &buf[0], uint32(len(buf)))
	if err != nil || n == 0 || int(n) > len(buf) {
		return p
	}
	return windows.UTF16ToString(buf[:n])
}

// SamePath reports whether listed, an ExecutablePath, names exe. Windows
// writes paths under a known folder, such as Program Files, as the
// folder's GUID followed by the rest ({6D809377-...}\App\app.exe), which
// matches by that rest. Short names in exe are expanded first.
func SamePath(listed, exe string) bool {
	exe = longPath(exe)
	if strings.HasPrefix(listed, "{") {
		if i := strings.Index(listed, `}\`); i > 0 {
			rest := filepath.Clean(listed[i+2:])
			e := filepath.Clean(exe)
			return len(e) > len(rest) && strings.EqualFold(e[len(e)-len(rest):], rest) && e[len(e)-len(rest)-1] == '\\'
		}
	}
	return strings.EqualFold(filepath.Clean(listed), filepath.Clean(exe))
}
