package main

import (
	"github.com/nsgo-dev/nsgo/core"

	"dr-launcher/internal/programs"
)

// Catalog holds the programs found in the Start Menu, scanned off the UI's
// goroutine.
type Catalog struct {
	app      *core.Scope
	programs *core.Signal[[]programs.Program]
	scanning bool
}

// NewCatalog makes an empty catalog owned by app.
func NewCatalog(app *core.Scope) *Catalog {
	return &Catalog{app: app, programs: core.NewSignalFunc[[]programs.Program](app, nil,
		func(a, b []programs.Program) bool { return false })}
}

// Programs returns the programs found so far, tracked.
func (c *Catalog) Programs() []programs.Program { return c.programs.Get() }

// Reload scans the Start Menu again unless a scan is running, and replaces
// the programs once it finishes.
func (c *Catalog) Reload() {
	if c.scanning {
		return
	}
	c.scanning = true
	go func() {
		found := programs.Scan(programs.StartMenuDirs())
		c.app.Post(func() {
			c.scanning = false
			c.programs.Set(found)
		})
	}()
}
