//go:build windows

package nobeep

import (
	"syscall"
	"testing"
)

func TestSilence(t *testing.T) {
	if err := Silence(); err != nil {
		t.Fatal(err)
	}
	if err := Silence(); err != nil {
		t.Fatalf("Silence again: %v", err)
	}
	slots, err := importSlots(msftedit.Handle(), "MessageBeep")
	if err != nil || len(slots) == 0 {
		t.Fatalf("importSlots = %v, %v", slots, err)
	}
	before := Silenced()
	for _, s := range slots {
		if *s != quiet {
			t.Fatalf("msftedit.dll's MessageBeep slot holds %#x, want the quiet stand-in %#x", *s, quiet)
		}
		// Calling through the slot is what RichEdit does to beep.
		if r, _, _ := syscall.SyscallN(*s, 0); r != 1 {
			t.Errorf("the stand-in returned %d, want 1 as MessageBeep's success", r)
		}
	}
	if got := Silenced() - before; got != int64(len(slots)) {
		t.Errorf("Silenced counted %d beeps, want %d", got, len(slots))
	}
	if got, _ := importSlots(msftedit.Handle(), "NoSuchFunction"); len(got) != 0 {
		t.Errorf("importSlots found %d slots for a function msftedit.dll does not import", len(got))
	}
}
