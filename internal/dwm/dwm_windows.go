// Package dwm asks the Desktop Window Manager for Windows 11's window look.
package dwm

import (
	"syscall"
	"unsafe"
)

// The values of dwmapi.h.
const (
	dwmwaWindowCornerPreference = 33 // DWMWA_WINDOW_CORNER_PREFERENCE
	dwmwcpRound                 = 2  // DWMWCP_ROUND
)

var setWindowAttribute = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")

// Round has DWM draw the top-level window hwnd with Windows 11's rounded
// corners, which bring its 1 px border and shadow with them, as Windows'
// own flyouts and menus have. NSGo opens a panel as a bare popup, which
// DWM leaves square, without a border or shadow. It reports whether DWM
// took the preference: Windows 10 and earlier have none, and stay square.
func Round(hwnd uintptr) bool {
	if setWindowAttribute.Find() != nil {
		return false
	}
	pref := int32(dwmwcpRound)
	hr, _, _ := setWindowAttribute.Call(hwnd, dwmwaWindowCornerPreference, uintptr(unsafe.Pointer(&pref)), unsafe.Sizeof(pref))
	return hr == 0
}
