//go:build windows

// Package nobeep keeps Windows' RichEdit from beeping. NSGo's text fields
// are windowless RichEdit controls (msftedit.dll) that it lets beep
// (TXTBIT_ALLOWBEEP), so a field beeps at a key it can do nothing with,
// such as Backspace with nothing before the caret; WPF's and WinUI's
// fields, as PowerToys Run's, never do. NSGo gives no way to turn it off,
// so Silence points msftedit.dll's import of MessageBeep, the call it
// beeps with, at a function that does nothing. The keys still reach the
// field and edit as before; only the sound goes.
package nobeep

import (
	"encoding/binary"
	"errors"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var (
	kernel32       = syscall.NewLazyDLL("kernel32.dll")
	virtualProtect = kernel32.NewProc("VirtualProtect")

	// msftedit is loaded by the name NSGo loads it by, so it is the same
	// module.
	msftedit = syscall.NewLazyDLL("msftedit.dll")

	// quiet is MessageBeep's stand-in: it reports success, as MessageBeep
	// does, without a sound, and counts the beeps it kept quiet.
	quiet = syscall.NewCallback(func(uType uintptr) uintptr { silenced.Add(1); return 1 })

	silenced atomic.Int64
)

// Silenced is how many beeps RichEdit asked for since Silence.
func Silenced() int64 { return silenced.Load() }

const (
	pageReadWrite = 0x04
	// The PE optional header's magic for 64-bit images, and the indices
	// of the import and delay-load import directories.
	magicPE32Plus     = 0x20b
	dirImport         = 1
	dirDelayImport    = 13
	delayAttrRVABased = 0x1
)

// Silence keeps RichEdit from beeping in this process. It loads
// msftedit.dll if NSGo has not yet.
func Silence() error {
	if err := msftedit.Load(); err != nil {
		return err
	}
	slots, err := importSlots(msftedit.Handle(), "MessageBeep")
	if err != nil {
		return err
	}
	if len(slots) == 0 {
		return errors.New("nobeep: msftedit.dll does not import MessageBeep")
	}
	for _, s := range slots {
		if err := write(s, quiet); err != nil {
			return err
		}
	}
	return nil
}

// write stores v in the import slot s, which is read-only once loaded.
func write(s *uintptr, v uintptr) error {
	var old uint32
	size := unsafe.Sizeof(*s)
	if r, _, err := virtualProtect.Call(uintptr(unsafe.Pointer(s)), size, pageReadWrite, uintptr(unsafe.Pointer(&old))); r == 0 {
		return err
	}
	*s = v
	virtualProtect.Call(uintptr(unsafe.Pointer(s)), size, uintptr(old), uintptr(unsafe.Pointer(&old)))
	return nil
}

// importSlots finds the import address table slots through which the
// loaded 64-bit module at base calls the function called name, whatever
// DLL or API set it imports it from, directly or delay-loaded. A
// delay-loaded slot holds a stub that resolves the function on its first
// call; replaced first, it is never resolved.
func importSlots(base uintptr, name string) ([]*uintptr, error) {
	// The module's image is mapped memory outside Go's heap, at base for
	// as long as the module stays loaded.
	image := *(*unsafe.Pointer)(unsafe.Pointer(&base))
	at := func(rva uint32) unsafe.Pointer { return unsafe.Add(image, rva) }
	u32 := func(rva uint32) uint32 { return *(*uint32)(at(rva)) }
	u64 := func(rva uint32) uint64 { return *(*uint64)(at(rva)) }
	named := func(rva uint32) bool {
		// IMAGE_IMPORT_BY_NAME: a 2-byte hint, then the name.
		b := unsafe.Slice((*byte)(at(rva+2)), len(name)+1)
		return string(b[:len(name)]) == name && b[len(name)] == 0
	}
	if *(*uint16)(at(0)) != 0x5a4d { // "MZ"
		return nil, errors.New("nobeep: not a PE image")
	}
	nt := u32(0x3c)
	if u32(nt) != 0x4550 { // "PE\0\0"
		return nil, errors.New("nobeep: no PE header")
	}
	opt := nt + 4 + 20
	if *(*uint16)(at(opt)) != magicPE32Plus {
		return nil, errors.New("nobeep: not a 64-bit image")
	}
	dir := func(i uint32) (rva, size uint32) {
		d := opt + 112 + i*8
		return u32(d), u32(d + 4)
	}
	// scan walks a null-terminated name table and its address table side
	// by side.
	var slots []*uintptr
	scan := func(names, addrs uint32) {
		for i := uint32(0); ; i++ {
			entry := u64(names + i*8)
			if entry == 0 {
				return
			}
			if entry>>63 == 0 && named(uint32(entry)) {
				slots = append(slots, (*uintptr)(at(addrs+i*8)))
			}
		}
	}

	// IMAGE_IMPORT_DESCRIPTOR, 20 bytes: the name table first, the
	// address table at 16; a zero one ends them.
	if rva, size := dir(dirImport); rva != 0 && size != 0 {
		for d := rva; ; d += 20 {
			desc := unsafe.Slice((*byte)(at(d)), 20)
			names, addrs := binary.LittleEndian.Uint32(desc[0:]), binary.LittleEndian.Uint32(desc[16:])
			if addrs == 0 {
				break
			}
			// Without a name table the address table holds addresses
			// once loaded, not names; such an import is not looked at.
			if names != 0 {
				scan(names, addrs)
			}
		}
	}
	// IMAGE_DELAYLOAD_DESCRIPTOR, 32 bytes: attributes, the DLL's name,
	// its handle, then the address table at 12 and the name table at 16.
	if rva, size := dir(dirDelayImport); rva != 0 && size != 0 {
		for d := rva; ; d += 32 {
			desc := unsafe.Slice((*byte)(at(d)), 32)
			attrs, dll := binary.LittleEndian.Uint32(desc[0:]), binary.LittleEndian.Uint32(desc[4:])
			if dll == 0 {
				break
			}
			if attrs&delayAttrRVABased == 0 {
				continue // the old form holds addresses, not RVAs; 64-bit images don't use it
			}
			scan(binary.LittleEndian.Uint32(desc[16:]), binary.LittleEndian.Uint32(desc[12:]))
		}
	}
	return slots, nil
}
