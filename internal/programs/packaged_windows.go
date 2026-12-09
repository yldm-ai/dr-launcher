//go:build windows

package programs

import (
	"runtime"
	"syscall"
	"unsafe"
)

var (
	ole32               = syscall.NewLazyDLL("ole32.dll")
	procCoInitializeEx  = ole32.NewProc("CoInitializeEx")
	procCoUninitialize  = ole32.NewProc("CoUninitialize")
	procCoTaskMemFree   = ole32.NewProc("CoTaskMemFree")
	procKnownFolderItem = shell32.NewProc("SHGetKnownFolderItem")
)

var (
	// FOLDERID_AppsFolder, {1e87508d-89c2-42f0-8a7e-645a0f50ca58}.
	folderApps = syscall.GUID{Data1: 0x1e87508d, Data2: 0x89c2, Data3: 0x42f0,
		Data4: [8]byte{0x8a, 0x7e, 0x64, 0x5a, 0x0f, 0x50, 0xca, 0x58}}
	// IID_IShellItem, {43826d1e-e718-42ee-bc55-a1e261c37bfe}.
	iidShellItem = syscall.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee,
		Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
	// BHID_EnumItems, {94f60519-2850-4924-aa5a-d15e84868039}.
	bhidEnumItems = syscall.GUID{Data1: 0x94f60519, Data2: 0x2850, Data3: 0x4924,
		Data4: [8]byte{0xaa, 0x5a, 0xd1, 0x5e, 0x84, 0x86, 0x80, 0x39}}
	// IID_IEnumShellItems, {70629033-e363-4a28-a567-0db78006e6d7}.
	iidEnumShellItems = syscall.GUID{Data1: 0x70629033, Data2: 0xe363, Data3: 0x4a28,
		Data4: [8]byte{0xa5, 0x67, 0x0d, 0xb7, 0x80, 0x06, 0xe6, 0xd7}}
)

const (
	coinitApartmentThreaded = 0x2
	sigdnNormalDisplay      = 0x00000000
	sigdnParentRelative     = 0x80018001
	// Vtable slots: IUnknown's Release, IShellItem's BindToHandler and
	// GetDisplayName, IEnumShellItems' Next.
	slotRelease        = 2
	slotBindToHandler  = 3
	slotGetDisplayName = 5
	slotNext           = 3
)

// Packaged lists the packaged apps, Microsoft Store apps and the like such
// as Windows Terminal, that the Start Menu's All apps shows. It reads the
// Shell's Applications folder (shell:AppsFolder), keeping the entries whose
// parsing name is an AUMID, "<package family name>!<app id>"; the
// folder's other entries are the Start Menu shortcuts Scan already finds.
// It returns nil if the folder cannot be read.
func Packaged() []Program {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded); int32(hr) >= 0 {
		defer procCoUninitialize.Call()
	}

	var folder unsafe.Pointer
	if hr, _, _ := procKnownFolderItem.Call(uintptr(unsafe.Pointer(&folderApps)), 0, 0,
		uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&folder))); int32(hr) < 0 || folder == nil {
		return nil
	}
	defer comCall(folder, slotRelease)

	var enum unsafe.Pointer
	if hr := comCall(folder, slotBindToHandler, 0, uintptr(unsafe.Pointer(&bhidEnumItems)),
		uintptr(unsafe.Pointer(&iidEnumShellItems)), uintptr(unsafe.Pointer(&enum))); int32(hr) < 0 || enum == nil {
		return nil
	}
	defer comCall(enum, slotRelease)

	var out []Program
	for {
		var item unsafe.Pointer
		var fetched uint32
		// S_FALSE, 1, says the folder has no more.
		if hr := comCall(enum, slotNext, 1, uintptr(unsafe.Pointer(&item)), uintptr(unsafe.Pointer(&fetched))); hr != 0 || fetched == 0 || item == nil {
			break
		}
		id := displayName(item, sigdnParentRelative)
		if IsAUMID(id) {
			if name := displayName(item, sigdnNormalDisplay); name != "" {
				out = append(out, Program{Name: name, Path: AppsFolderPrefix + id, Ext: ExtPackaged})
			}
		}
		comCall(item, slotRelease)
	}
	return out
}

// displayName is the item's name of the given kind, or "".
func displayName(item unsafe.Pointer, sigdn uint32) string {
	var p *uint16
	if hr := comCall(item, slotGetDisplayName, uintptr(sigdn), uintptr(unsafe.Pointer(&p))); int32(hr) < 0 || p == nil {
		return ""
	}
	defer procCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	return utf16PtrToString(p)
}

func utf16PtrToString(p *uint16) string {
	n := 0
	for ptr := unsafe.Pointer(p); *(*uint16)(ptr) != 0; ptr = unsafe.Add(ptr, 2) {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}

// comCall calls method slot of the COM object obj, whose first word points
// at its vtable.
func comCall(obj unsafe.Pointer, slot int, args ...uintptr) uintptr {
	vtbl := *(*unsafe.Pointer)(obj)
	fn := *(*uintptr)(unsafe.Add(vtbl, uintptr(slot)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{uintptr(obj)}, args...)...)
	return r
}
