//go:build windows

package programs

import (
	"strings"
	"testing"
)

// TestPackaged reads this machine's packaged apps, which every Windows
// 10 and 11 has some of, such as Settings.
func TestPackaged(t *testing.T) {
	apps := Packaged()
	if len(apps) == 0 {
		t.Fatal("Packaged found no apps")
	}
	for _, a := range apps {
		if a.Name == "" || !a.IsPackaged() || !strings.HasPrefix(a.Path, AppsFolderPrefix) ||
			!IsAUMID(strings.TrimPrefix(a.Path, AppsFolderPrefix)) {
			t.Errorf("Packaged returned %+v", a)
		}
	}
	t.Logf("%d packaged apps, such as %+v", len(apps), apps[0])
}
