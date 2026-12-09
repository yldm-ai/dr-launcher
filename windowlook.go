package main

import (
	"log"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"

	"dr-launcher/internal/dwm"
)

// roundWindow gives the panel cx is in Windows 11's rounded corners, border
// and shadow, as PowerToys Run's window and the system's menus have, once
// Windows created it. NSGo opens panels as bare popups, which DWM draws
// square and without either.
func roundWindow(cx *core.Scope) {
	done := false
	cx.Effect(func() {
		h, ok := desktop.NativeWindow(cx)
		if done || !ok || h.Kind != desktop.NativeHandleWin32 {
			return
		}
		done = true
		if !dwm.Round(h.Handle) {
			log.Print("rounded corners unavailable: Windows draws this panel square")
		}
	})
}
