package main

import (
	"syscall"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"

	"dr-launcher/internal/imm"
	"dr-launcher/internal/tsf"
	"dr-launcher/internal/winmsg"
)

// Win32 messages and values the window hooks below use (winuser.h).
const (
	wmTimer           = 0x0113
	wmMouseMove       = 0x0200
	wmNCHitTest       = 0x0084
	wmNCMouseMove     = 0x00a0
	wmNCLButtonDown   = 0x00a1
	wmNCLButtonUp     = 0x00a2
	wmNCLButtonDblClk = 0x00a3
	wmNCMouseLeave    = 0x02a2
	htMaxButton       = 9
	tmeLeave          = 0x2
	tmeNonClient      = 0x10
	// compositionTimer is the id of the launcher's timer that asks the
	// input method whether it composes, every compositionPoll ms.
	compositionTimer = 0x44524c31
	compositionPoll  = 60
)

var (
	user32              = syscall.NewLazyDLL("user32.dll")
	setTimer            = user32.NewProc("SetTimer")
	getForegroundWindow = user32.NewProc("GetForegroundWindow")
	getClientRect       = user32.NewProc("GetClientRect")
	screenToClient      = user32.NewProc("ScreenToClient")
	getDpiForWindow     = user32.NewProc("GetDpiForWindow")
	trackMouseEvent     = user32.NewProc("TrackMouseEvent")
)

// windowHandle calls fn once with the HWND of the window cx is in, once
// Windows created it; never in tests or off Windows.
func windowHandle(cx *core.Scope, fn func(hwnd uintptr)) {
	done := false
	cx.Effect(func() {
		h, ok := desktop.NativeWindow(cx)
		if done || !ok || h.Kind != desktop.NativeHandleWin32 {
			return
		}
		done = true
		fn(h.Handle)
	})
}

// watchComposition calls set with whether an input method composes in the
// window cx is in, as it starts and stops. NSGo reports only IMM32's
// compositions (core.Input's OnCompositionChange); a TSF input method,
// such as PIME, composes into RichEdit without them, so the window's own
// thread asks TSF, and IMM32 too, while the window has the focus.
func watchComposition(cx *core.Scope, set func(bool)) {
	windowHandle(cx, func(hwnd uintptr) {
		timer, last := false, false
		winmsg.Hook(hwnd, func(hwnd, msg, wParam, lParam uintptr) (uintptr, bool) {
			if !timer {
				timer = true
				setTimer.Call(hwnd, compositionTimer, compositionPoll, 0)
			}
			if msg != wmTimer || wParam != compositionTimer {
				return 0, false
			}
			now := false
			if fg, _, _ := getForegroundWindow.Call(); fg == hwnd {
				now = tsf.Composing() || imm.Composition(hwnd) != ""
			}
			if now != last {
				last = now
				cx.Post(func() { set(now) })
			}
			return 0, true
		})
	})
}

// snapMaximize has Windows treat the settings window's maximize button
// (captionButtons) as the system's, so that the pointer resting on it
// shows Windows 11's snap layouts: its hit test answers HTMAXBUTTON there.
// The pointer over it is then in the non-client area, where the view gets
// no mouse events, so hover and pressed come from the non-client messages,
// and a click there maximizes or restores the window.
func snapMaximize(cx *core.Scope, hovered, pressed *core.Signal[bool]) {
	windowHandle(cx, func(hwnd uintptr) {
		set := func(s *core.Signal[bool], v bool) { cx.Post(func() { s.Set(v) }) }
		over, down := false, false
		setOver := func(v bool) {
			if v != over {
				over = v
				set(hovered, v)
			}
			if !v && down {
				down = false
				set(pressed, false)
			}
		}
		winmsg.Hook(hwnd, func(hwnd, msg, wParam, lParam uintptr) (uintptr, bool) {
			switch msg {
			case wmNCHitTest:
				if onMaximize(hwnd, lParam) {
					return htMaxButton, true
				}
			case wmNCMouseMove:
				if wParam == htMaxButton {
					setOver(true)
					tme := struct {
						size, flags uint32
						hwnd        uintptr
						hover       uint32
					}{flags: tmeLeave | tmeNonClient, hwnd: hwnd}
					tme.size = uint32(unsafe.Sizeof(tme))
					trackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
					return 0, true
				}
				setOver(false)
			case wmNCMouseLeave, wmMouseMove:
				setOver(false)
			case wmNCLButtonDown, wmNCLButtonDblClk:
				if wParam == htMaxButton {
					// Not DefWindowProc's: it would track and draw the
					// classic button.
					down = true
					set(pressed, true)
					return 0, true
				}
			case wmNCLButtonUp:
				if wParam == htMaxButton {
					if down {
						down = false
						set(pressed, false)
						cx.Post(func() { desktop.ToggleMaximize(cx) })
					}
					return 0, true
				}
			}
			return 0, false
		})
	})
}

// onMaximize reports whether the screen point in a hit test's lParam is on
// the maximize button: captionButtons' middle one, from the client area's
// top right corner.
func onMaximize(hwnd, lParam uintptr) bool {
	pt := struct{ x, y int32 }{int32(int16(lParam)), int32(int16(lParam >> 16))}
	screenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
	var client struct{ left, top, right, bottom int32 }
	getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	scale := float32(96)
	if dpi, _, _ := getDpiForWindow.Call(hwnd); dpi != 0 {
		scale = float32(dpi)
	}
	scale /= 96
	right := float32(client.right) - captionButtonWidth*scale
	left := right - captionButtonWidth*scale
	x, y := float32(pt.x), float32(pt.y)
	return x >= left && x < right && y >= 0 && y < captionButtonHeight*scale
}
