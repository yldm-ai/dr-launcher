//go:build windows

package traypin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// TestSamePathShortName matches a path given in 8.3 short names, as a
// process started from %TEMP% reports its own, to the long one Windows
// lists.
func TestSamePathShortName(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "A Long Directory Name")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "DR Launcher.exe")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	// The temporary directory may itself be named short, as %TEMP% often is.
	long := longPath(file)
	if !strings.Contains(long, "A Long Directory Name") || strings.Contains(long, "~") {
		t.Fatalf("longPath(%q) = %q, want no short names", file, long)
	}
	buf := make([]uint16, windows.MAX_PATH)
	n, err := windows.GetShortPathName(windows.StringToUTF16Ptr(long), &buf[0], uint32(len(buf)))
	if err != nil || n == 0 {
		t.Skipf("no short names on this volume: %v", err)
	}
	short := windows.UTF16ToString(buf[:n])
	if short == long {
		t.Skip("8.3 names are disabled on this volume")
	}
	if !SamePath(long, short) {
		t.Errorf("SamePath(%q, %q) = false, want true", long, short)
	}
}

func TestSamePath(t *testing.T) {
	for _, c := range []struct {
		listed, exe string
		want        bool
	}{
		{`C:\Apps\DR Launcher.exe`, `c:\apps\dr launcher.exe`, true},
		{`C:\Apps\DR Launcher.exe`, `C:\Apps\Other.exe`, false},
		{`{6D809377-6AF0-444B-8957-A3773F02200E}\DR Launcher\DR Launcher.exe`, `C:\Program Files\DR Launcher\DR Launcher.exe`, true},
		{`{6D809377-6AF0-444B-8957-A3773F02200E}\DR Launcher\DR Launcher.exe`, `C:\Program Files\XDR Launcher\DR Launcher.exe`, false},
		{`{6D809377-6AF0-444B-8957-A3773F02200E}\DR Launcher.exe`, `DR Launcher.exe`, false},
	} {
		if got := SamePath(c.listed, c.exe); got != c.want {
			t.Errorf("SamePath(%q, %q) = %v, want %v", c.listed, c.exe, got, c.want)
		}
	}
}
