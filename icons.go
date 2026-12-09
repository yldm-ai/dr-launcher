package main

import (
	"image"

	"github.com/nsgo-dev/nsgo/core"

	"dr-launcher/internal/shellicon"
)

// IconPixels is the size icons are read at: 32 points at 200 %.
const IconPixels = 64

// Icons caches programs' icons, read off the UI's goroutine as rows ask
// for them.
type Icons struct {
	app     *core.Scope
	load    func(path string, size int) (*image.RGBA, error)
	version *core.Signal[int]
	cache   map[string]*image.RGBA
	pending map[string]bool
}

// NewIcons makes an empty cache owned by app that reads icons from the
// Windows Shell.
func NewIcons(app *core.Scope) *Icons {
	return &Icons{app: app, load: shellicon.Load, version: core.NewSignal(app, 0),
		cache: map[string]*image.RGBA{}, pending: map[string]bool{}}
}

// Get returns path's icon, or nil until it is read or when it has none,
// tracked so a binding shows it once it arrives.
func (ic *Icons) Get(path string) *image.RGBA {
	ic.version.Get()
	return ic.cache[path]
}

// Request reads the icons of paths not read or being read yet.
func (ic *Icons) Request(paths []string) {
	var todo []string
	for _, p := range paths {
		if _, done := ic.cache[p]; done || ic.pending[p] {
			continue
		}
		ic.pending[p] = true
		todo = append(todo, p)
	}
	if len(todo) == 0 {
		return
	}
	go func() {
		for _, p := range todo {
			img, err := ic.load(p, IconPixels)
			if err != nil {
				img = nil // remembered as having none, so it isn't read again
			}
			ic.app.Post(func() {
				delete(ic.pending, p)
				ic.cache[p] = img
				ic.version.Update(func(v int) int { return v + 1 })
			})
		}
	}()
}
