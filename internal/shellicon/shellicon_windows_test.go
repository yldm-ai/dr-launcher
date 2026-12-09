//go:build windows

package shellicon

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSystemIcons(t *testing.T) {
	win := os.Getenv("SystemRoot")
	if win == "" {
		t.Skip("no SystemRoot")
	}
	for _, path := range []string{
		filepath.Join(win, "notepad.exe"),
		filepath.Join(win, "explorer.exe"),
	} {
		img, err := Load(path, 64)
		if err != nil {
			t.Fatalf("Load(%s): %v", path, err)
		}
		b := img.Bounds()
		if b.Dx() == 0 || b.Dy() == 0 || b.Dx() > 64 || b.Dy() > 64 {
			t.Fatalf("Load(%s) is %v, want at most 64 px square", path, b)
		}
		opaque := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 0 {
				opaque++
			}
			if p := img.Pix[i-3 : i+1]; p[0] > p[3] || p[1] > p[3] || p[2] > p[3] {
				t.Fatalf("Load(%s) is not premultiplied at %d: %v", path, i/4, p)
			}
		}
		if opaque == 0 || opaque == len(img.Pix)/4 {
			t.Errorf("Load(%s) has %d of %d pixels drawn, want an icon with a transparent edge", path, opaque, len(img.Pix)/4)
		}
	}
}

func TestLoadMissing(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.lnk"), 32); err == nil {
		t.Error("Load of a missing file succeeded")
	}
}

// TestLoadPackagedAppIcon reads a packaged app's icon by its AppsFolder
// path, as the launcher does; Settings is on every Windows 10 and 11.
func TestLoadPackagedAppIcon(t *testing.T) {
	path := `shell:AppsFolder\windows.immersivecontrolpanel_cw5n1h2txyewy!microsoft.windows.immersivecontrolpanel`
	img, err := Load(path, 64)
	if err != nil {
		t.Fatalf("Load(%s): %v", path, err)
	}
	if b := img.Bounds(); b.Dx() == 0 || b.Dy() == 0 {
		t.Fatalf("Load(%s) is empty", path)
	}
}
