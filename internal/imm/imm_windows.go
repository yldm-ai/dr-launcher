// Package imm reads an input method's composition through IMM32.
package imm

import (
	"syscall"
	"unsafe"
)

var (
	imm32                    = syscall.NewLazyDLL("imm32.dll")
	immGetContext            = imm32.NewProc("ImmGetContext")
	immReleaseContext        = imm32.NewProc("ImmReleaseContext")
	immGetCompositionStringW = imm32.NewProc("ImmGetCompositionStringW")
)

const gcsCompStr = 0x0008 // GCS_COMPSTR

// Composition returns the text an input method composes in the window
// hwnd, which must belong to the calling thread; "" when none.
func Composition(hwnd uintptr) string {
	if immGetContext.Find() != nil {
		return ""
	}
	himc, _, _ := immGetContext.Call(hwnd)
	if himc == 0 {
		return ""
	}
	defer immReleaseContext.Call(hwnd, himc)
	n, _, _ := immGetCompositionStringW.Call(himc, gcsCompStr, 0, 0)
	if int32(n) <= 0 {
		return ""
	}
	buf := make([]uint16, n/2)
	immGetCompositionStringW.Call(himc, gcsCompStr, uintptr(unsafe.Pointer(&buf[0])), n)
	return syscall.UTF16ToString(buf)
}
