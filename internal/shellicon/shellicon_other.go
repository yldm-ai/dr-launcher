//go:build !windows

// Package shellicon reads the icon Explorer shows for a file; only Windows
// has one.
package shellicon

import (
	"errors"
	"image"
)

// Load is only implemented on Windows.
func Load(path string, size int) (*image.RGBA, error) {
	return nil, errors.New("shellicon: only supported on Windows")
}
