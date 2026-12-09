package main

import "github.com/nsgo-dev/nsgo/core"

// panelGap is the space NSGo leaves between a panel and the rectangle
// Window.ShowAt places it beside.
const panelGap = 6

// launcherAnchor returns where to show the launcher with ShowAt and
// core.PlaceBottom: as PowerToys Run's MoveToDesiredPosition places it on
// the monitor with the pointer, centered across the work area, its top a
// quarter of the way down what the search box leaves of it. The panel
// keeps that top as its results grow. ok is false where no display holds
// the pointer.
func launcherAnchor(displays []core.DisplayInfo, pointer core.Point, havePointer bool) (core.Bounds, bool) {
	var on *core.DisplayInfo
	for i := range displays {
		d := &displays[i]
		if havePointer && d.Frame.Contains(pointer) {
			on = d
			break
		}
		if on == nil && d.Main {
			on = d
		}
	}
	if on == nil {
		return core.Bounds{}, false
	}
	work := on.VisibleFrame
	top := work.Origin.Y + (work.Size.Height-SearchBoxHeight)/4
	return core.Bounds{Origin: core.Point{X: work.Origin.X + work.Size.Width/2, Y: top - panelGap}}, true
}
