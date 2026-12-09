// Package winmsg sees the messages of NSGo's windows before NSGo does, for
// what NSGo does not do itself: it replaces a window's procedure
// (GWLP_WNDPROC), which Windows lets any thread of the window's process
// do, and its handler runs on the window's own thread, where the window's
// input method and its title bar's hit testing live.
package winmsg

import (
	"sync"
	"syscall"
)

// Handler sees a message first; handled says it answered it with result,
// else the window's own procedure gets it.
type Handler func(hwnd, msg, wParam, lParam uintptr) (result uintptr, handled bool)

const (
	gwlpWndProc = ^uintptr(3) // GWLP_WNDPROC, -4
	wmNCDestroy = 0x0082
)

var (
	user32            = syscall.NewLazyDLL("user32.dll")
	setWindowLongPtrW = user32.NewProc("SetWindowLongPtrW")
	callWindowProcW   = user32.NewProc("CallWindowProcW")

	mu      sync.Mutex
	windows = map[uintptr]*entry{}
	proc    = syscall.NewCallback(windowProc)
)

type entry struct {
	old     uintptr
	handler Handler
}

// Hook has handler see hwnd's messages until the window is destroyed. A
// window hooked already keeps its first handler.
func Hook(hwnd uintptr, handler Handler) bool {
	mu.Lock()
	defer mu.Unlock()
	if _, ok := windows[hwnd]; ok || hwnd == 0 {
		return false
	}
	e := &entry{handler: handler}
	windows[hwnd] = e
	old, _, _ := setWindowLongPtrW.Call(hwnd, gwlpWndProc, proc)
	if old == 0 {
		delete(windows, hwnd)
		return false
	}
	e.old = old
	return true
}

func windowProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	mu.Lock()
	e := windows[hwnd]
	if msg == wmNCDestroy && e != nil {
		// The window goes: its own procedure comes back for its last message.
		setWindowLongPtrW.Call(hwnd, gwlpWndProc, e.old)
		delete(windows, hwnd)
	}
	mu.Unlock()
	if e == nil {
		return 0
	}
	if msg != wmNCDestroy {
		if r, handled := e.handler(hwnd, msg, wParam, lParam); handled {
			return r
		}
	}
	r, _, _ := callWindowProcW.Call(e.old, hwnd, msg, wParam, lParam)
	return r
}
