// Command genicon draws DR Launcher's icon, a white magnifier on a blue
// rounded square in the Fluent style, into assets/: Icon.png at 1024 px
// for the app and tray.png at 32 px for the notification area, each drawn
// at its own size so the small one stays sharp.
//
//	go run ./tools/genicon
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
)

func main() {
	for _, f := range []struct {
		name string
		size int
		// margin is the transparent border, as a share of the size.
		margin float64
	}{
		{"Icon.png", 1024, 0.06},
		{"tray.png", 32, 0.03},
	} {
		if err := write(filepath.Join("assets", f.name), draw(f.size, f.margin)); err != nil {
			log.Fatal(err)
		}
	}
}

func write(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(out, img); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// Fluent's brand blues: the gradient runs from the light one at the top
// left to the deep one at the bottom right.
var (
	light = [3]float64{0x4c, 0xa6, 0xf5}
	deep  = [3]float64{0x0f, 0x5f, 0xc2}
)

func draw(size int, margin float64) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	s := float64(size)
	px := 1 / s // one pixel in unit coordinates
	half := 0.5 - margin
	radius := half * 0.44

	// The magnifier: a ring and a handle at 45 degrees.
	ringC := [2]float64{0.445, 0.445}
	ringR, ringW := 0.175, 0.068
	handleA := [2]float64{ringC[0] + (ringR+ringW/2)*math.Sqrt2/2, ringC[1] + (ringR+ringW/2)*math.Sqrt2/2}
	handleB := [2]float64{0.715, 0.715}
	handleW := 0.082
	if size <= 48 {
		// Thicker strokes keep the small icon readable.
		ringR, ringW, handleW = 0.17, 0.095, 0.11
	}

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			p := [2]float64{(float64(x) + 0.5) / s, (float64(y) + 0.5) / s}
			bg := coverage(roundedRect(p, half, radius), px)
			if bg == 0 {
				continue
			}
			t := (p[0] + p[1]) / 2
			var c [3]float64
			for i := range c {
				c[i] = light[i] + (deep[i]-light[i])*t
			}
			// A soft sheen across the top.
			sheen := math.Max(0, 0.35-p[1]) * 0.35
			for i := range c {
				c[i] += (255 - c[i]) * sheen
			}
			fg := math.Max(
				coverage(math.Abs(dist(p, ringC)-ringR)-ringW/2, px),
				coverage(segment(p, handleA, handleB)-handleW/2, px))
			for i := range c {
				c[i] += (255 - c[i]) * fg
			}
			img.SetNRGBA(x, y, color.NRGBA{uint8(c[0] + 0.5), uint8(c[1] + 0.5), uint8(c[2] + 0.5), uint8(bg*255 + 0.5)})
		}
	}
	return img
}

// coverage turns a signed distance, negative inside, into how much of the
// pixel the shape covers.
func coverage(d, px float64) float64 { return math.Max(0, math.Min(1, 0.5-d/px)) }

func dist(a, b [2]float64) float64 { return math.Hypot(a[0]-b[0], a[1]-b[1]) }

// roundedRect is the signed distance to a square centered in the unit
// square, half wide, with corners of radius r.
func roundedRect(p [2]float64, half, r float64) float64 {
	qx := math.Abs(p[0]-0.5) - (half - r)
	qy := math.Abs(p[1]-0.5) - (half - r)
	return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - r
}

// segment is the distance from p to the segment ab.
func segment(p, a, b [2]float64) float64 {
	ab := [2]float64{b[0] - a[0], b[1] - a[1]}
	ap := [2]float64{p[0] - a[0], p[1] - a[1]}
	t := math.Max(0, math.Min(1, (ap[0]*ab[0]+ap[1]*ab[1])/(ab[0]*ab[0]+ab[1]*ab[1])))
	return dist(p, [2]float64{a[0] + ab[0]*t, a[1] + ab[1]*t})
}
