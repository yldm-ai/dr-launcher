package programs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanAndSearch(t *testing.T) {
	user, common := t.TempDir(), t.TempDir()
	for _, f := range []string{
		filepath.Join(user, "Visual Studio Code.lnk"),
		filepath.Join(user, "Tools", "Windows Terminal.lnk"),
		filepath.Join(user, "readme.txt"),
		filepath.Join(common, "visual studio code.lnk"), // the same name again
		filepath.Join(common, "Steam Game.url"),
		filepath.Join(common, "Calculator.EXE"),
	} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	progs := Scan([]string{user, common})
	var names []string
	for _, p := range progs {
		names = append(names, p.Name)
	}
	want := []string{"Calculator", "Steam Game", "Visual Studio Code", "Windows Terminal"}
	if len(names) != len(want) {
		t.Fatalf("Scan names = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("Scan names = %v, want %v", names, want)
		}
	}
	if progs[0].Ext != "exe" {
		t.Errorf("Calculator ext = %q, want exe", progs[0].Ext)
	}
	if got := progs[2].Path; got != filepath.Join(user, "Visual Studio Code.lnk") {
		t.Errorf("duplicate kept %q, want the user's", got)
	}

	hits := Search(progs, "vsc", 5)
	if len(hits) == 0 || hits[0].Name != "Visual Studio Code" {
		t.Fatalf("Search(vsc) = %+v, want Visual Studio Code first", hits)
	}
	if hits := Search(progs, "term", 5); len(hits) != 1 || hits[0].Name != "Windows Terminal" {
		t.Errorf("Search(term) = %+v, want only Windows Terminal", hits)
	}
	if hits := Search(progs, "  ", 5); hits != nil {
		t.Errorf("Search(blank) = %+v, want none", hits)
	}
	if hits := Search(progs, "a", 2); len(hits) > 2 {
		t.Errorf("Search limit 2 returned %d hits", len(hits))
	}
}
