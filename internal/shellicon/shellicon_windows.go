//go:build windows

// Package shellicon reads the icon Explorer shows for a file, through the
// Windows Shell's IShellItemImageFactory: a shortcut's target's icon, an
// Internet shortcut's site or browser icon, an executable's own.
package shellicon

import (
	"errors"
	"fmt"
	"image"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	ole32    = syscall.NewLazyDLL("ole32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
	coInit   = ole32.NewProc("CoInitializeEx")
	createSI = shell32.NewProc("SHCreateItemFromParsingName")
	getObj   = gdi32.NewProc("GetObjectW")
	getBits  = gdi32.NewProc("GetDIBits")
	delObj   = gdi32.NewProc("DeleteObject")
	getDC    = user32.NewProc("GetDC")
	relDC    = user32.NewProc("ReleaseDC")
)

// IID_IShellItemImageFactory, {bcc18b79-ba16-442f-80c4-8a59c30c463b}.
var iidImageFactory = syscall.GUID{Data1: 0xbcc18b79, Data2: 0xba16, Data3: 0x442f,
	Data4: [8]byte{0x80, 0xc4, 0x8a, 0x59, 0xc3, 0x0c, 0x46, 0x3b}}

const (
	coinitApartmentThreaded = 0x2
	siigbfIconOnly          = 0x4
	// The vtable slots of IShellItemImageFactory: IUnknown's three, then GetImage.
	slotRelease  = 2
	slotGetImage = 3
)

type request struct {
	path string
	size int
	done chan result
}

type result struct {
	img *image.RGBA
	err error
}

var requests = make(chan request)

func init() { go worker() }

// worker owns one OS thread with COM initialized, which the Shell needs.
func worker() {
	runtime.LockOSThread()
	coInit.Call(0, coinitApartmentThreaded)
	for r := range requests {
		img, err := load(r.path, r.size)
		r.done <- result{img, err}
	}
}

// Load returns path's icon size pixels square, premultiplied as image.RGBA
// is. It waits for the Shell, which may read the disk, so call it off the
// UI's goroutine; calls run one at a time.
func Load(path string, size int) (*image.RGBA, error) {
	done := make(chan result, 1)
	requests <- request{path, size, done}
	r := <-done
	return r.img, r.err
}

func load(path string, size int) (*image.RGBA, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	var factory unsafe.Pointer // COM memory, outside Go's heap
	if hr, _, _ := createSI.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&iidImageFactory)),
		uintptr(unsafe.Pointer(&factory))); int32(hr) < 0 || factory == nil {
		return nil, fmt.Errorf("SHCreateItemFromParsingName %q: 0x%08x", path, uint32(hr))
	}
	defer comCall(factory, slotRelease)

	// GetImage takes a SIZE by value, which fits one register as two int32s.
	sz := uintptr(uint32(size)) | uintptr(uint32(size))<<32
	var hbm uintptr
	if hr := comCall(factory, slotGetImage, sz, siigbfIconOnly, uintptr(unsafe.Pointer(&hbm))); int32(hr) < 0 || hbm == 0 {
		return nil, fmt.Errorf("GetImage %q: 0x%08x", path, uint32(hr))
	}
	defer delObj.Call(hbm)
	return pixels(hbm)
}

// comCall calls method slot of the COM object obj, whose first word points
// at its vtable.
func comCall(obj unsafe.Pointer, slot int, args ...uintptr) uintptr {
	vtbl := *(*unsafe.Pointer)(obj)
	fn := *(*uintptr)(unsafe.Add(vtbl, uintptr(slot)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{uintptr(obj)}, args...)...)
	return r
}

// bitmap is BITMAP.
type bitmap struct {
	Type, Width, Height, WidthBytes int32
	Planes, BitsPixel               uint16
	Bits                            uintptr
}

// bitmapInfoHeader is BITMAPINFOHEADER.
type bitmapInfoHeader struct {
	Size                         uint32
	Width, Height                int32
	Planes, BitCount             uint16
	Compression, SizeImage       uint32
	XPelsPerMeter, YPelsPerMeter int32
	ClrUsed, ClrImportant        uint32
}

// pixels copies hbm out as 32-bit top-down BGRA and converts it.
func pixels(hbm uintptr) (*image.RGBA, error) {
	var bm bitmap
	if n, _, _ := getObj.Call(hbm, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm))); n == 0 || bm.Width <= 0 || bm.Height <= 0 {
		return nil, errors.New("GetObject failed")
	}
	w, h := int(bm.Width), int(bm.Height)
	bi := bitmapInfoHeader{Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	bi.Size = uint32(unsafe.Sizeof(bi))
	buf := make([]byte, w*h*4)
	dc, _, _ := getDC.Call(0)
	defer relDC.Call(0, dc)
	if n, _, _ := getBits.Call(dc, hbm, 0, uintptr(h), uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&bi)), 0); n == 0 {
		return nil, errors.New("GetDIBits failed")
	}
	return toRGBA(buf, w, h), nil
}

// toRGBA turns BGRA into premultiplied RGBA. The Shell's bitmaps carry
// alpha but not always premultiplied: a channel above its alpha shows a
// straight one, which is premultiplied here. A bitmap with no alpha at all
// is an old icon drawn opaque.
func toRGBA(bgra []byte, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	straight, anyAlpha := false, false
	for i := 0; i < len(bgra); i += 4 {
		a := bgra[i+3]
		if a != 0 {
			anyAlpha = true
		}
		if bgra[i] > a || bgra[i+1] > a || bgra[i+2] > a {
			straight = true
		}
	}
	for i := 0; i < len(bgra); i += 4 {
		b, g, r, a := uint32(bgra[i]), uint32(bgra[i+1]), uint32(bgra[i+2]), uint32(bgra[i+3])
		switch {
		case !anyAlpha:
			a = 255
		case straight:
			r, g, b = r*a/255, g*a/255, b*a/255
		}
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = uint8(r), uint8(g), uint8(b), uint8(a)
	}
	return img
}
