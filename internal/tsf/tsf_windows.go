// Package tsf asks the Text Services Framework whether an input method is
// composing on the calling thread. Input methods built on TSF, such as
// PIME, compose straight into RichEdit's text store and send none of the
// IMM32 messages (WM_IME_STARTCOMPOSITION) NSGo watches for.
package tsf

import (
	"syscall"
	"unsafe"
)

type guid struct {
	d1     uint32
	d2, d3 uint16
	d4     [8]byte
}

var (
	clsidThreadMgr        = guid{0x529a9e6b, 0x6587, 0x4f23, [8]byte{0xab, 0x9e, 0x9c, 0x7d, 0x68, 0x3e, 0x3c, 0x50}}
	iidThreadMgr          = guid{0xaa80e801, 0x2021, 0x11d2, [8]byte{0x93, 0xe0, 0x00, 0x60, 0xb0, 0x67, 0xb8, 0x6e}}
	iidContextComposition = guid{0xd40c8aae, 0xac92, 0x4fc7, [8]byte{0x9a, 0x11, 0x0e, 0xe0, 0xe2, 0x3a, 0xa3, 0x9b}}
	coCreateInstance      = syscall.NewLazyDLL("ole32.dll").NewProc("CoCreateInstance")
	threadMgr             uintptr // the thread's ITfThreadMgr, kept
)

// Vtable slots (msctf.h).
const (
	slotQueryInterface  = 0
	slotRelease         = 2
	threadMgrGetFocus   = 7 // ITfThreadMgr::GetFocus
	docMgrGetTop        = 6 // ITfDocumentMgr::GetTop
	ctxEnumCompositions = 4 // ITfContextComposition::EnumCompositions
	enumNext            = 4 // IEnumITfCompositionView::Next
)

func call(obj uintptr, slot int, args ...uintptr) uintptr {
	// obj points at the object, whose first word points at its vtable.
	vtbl := **(***[16]uintptr)(unsafe.Pointer(&obj))
	r, _, _ := syscall.SyscallN(vtbl[slot], append([]uintptr{obj}, args...)...)
	return r
}

func release(obj uintptr) {
	if obj != 0 {
		call(obj, slotRelease)
	}
}

// Composing reports whether an input method composes in the document that
// has TSF's focus on the calling thread, which must be the window's. It
// is false where TSF is unavailable.
func Composing() bool {
	if threadMgr == 0 {
		// CLSID_TF_ThreadMgr gives the thread's own manager, the one
		// RichEdit uses.
		if coCreateInstance.Find() != nil {
			return false
		}
		if hr, _, _ := coCreateInstance.Call(uintptr(unsafe.Pointer(&clsidThreadMgr)), 0, 1, // CLSCTX_INPROC_SERVER
			uintptr(unsafe.Pointer(&iidThreadMgr)), uintptr(unsafe.Pointer(&threadMgr))); hr != 0 {
			threadMgr = 0
			return false
		}
	}
	var doc, ctx, comp, enum, view uintptr
	if call(threadMgr, threadMgrGetFocus, uintptr(unsafe.Pointer(&doc))) != 0 || doc == 0 {
		return false
	}
	defer release(doc)
	if call(doc, docMgrGetTop, uintptr(unsafe.Pointer(&ctx))) != 0 || ctx == 0 {
		return false
	}
	defer release(ctx)
	if call(ctx, slotQueryInterface, uintptr(unsafe.Pointer(&iidContextComposition)), uintptr(unsafe.Pointer(&comp))) != 0 || comp == 0 {
		return false
	}
	defer release(comp)
	if call(comp, ctxEnumCompositions, uintptr(unsafe.Pointer(&enum))) != 0 || enum == 0 {
		return false
	}
	defer release(enum)
	var fetched uint32
	call(enum, enumNext, 1, uintptr(unsafe.Pointer(&view)), uintptr(unsafe.Pointer(&fetched)))
	release(view)
	return fetched == 1
}
