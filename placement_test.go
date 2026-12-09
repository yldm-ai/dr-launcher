package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestLauncherAnchor(t *testing.T) {
	bounds := func(x, y, w, h core.Points) core.Bounds {
		return core.Bounds{Origin: core.Point{X: x, Y: y}, Size: core.Size{Width: w, Height: h}}
	}
	displays := []core.DisplayInfo{
		{ID: "main", Main: true, Frame: bounds(0, 0, 1920, 1080), VisibleFrame: bounds(0, 0, 1920, 1032)},
		{ID: "right", Frame: bounds(1920, 0, 1280, 1024), VisibleFrame: bounds(1920, 40, 1280, 984)},
	}
	for _, c := range []struct {
		name    string
		pointer core.Point
		have    bool
		want    core.Point
	}{
		{"main", core.Point{X: 100, Y: 100}, true, core.Point{X: 960, Y: (1032-56)/4 - panelGap}},
		{"right", core.Point{X: 2000, Y: 500}, true, core.Point{X: 1920 + 640, Y: 40 + (984-56)/4 - panelGap}},
		{"no pointer", core.Point{}, false, core.Point{X: 960, Y: (1032-56)/4 - panelGap}},
	} {
		got, ok := launcherAnchor(displays, c.pointer, c.have)
		if !ok || got.Origin != c.want || got.Size != (core.Size{}) {
			t.Errorf("%s: launcherAnchor = %v, %v, want origin %v", c.name, got, ok, c.want)
		}
	}
	if _, ok := launcherAnchor(nil, core.Point{}, true); ok {
		t.Error("launcherAnchor without displays reports a place")
	}
}
