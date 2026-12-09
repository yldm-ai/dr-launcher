//go:build !windows

package winmsg

// Handler sees a window's message first.
type Handler func(hwnd, msg, wParam, lParam uintptr) (result uintptr, handled bool)

// Hook does nothing off Windows.
func Hook(hwnd uintptr, handler Handler) bool { return false }
