// Command icongen draws the app icon: a block with a name tag hanging off it.
//
//	go run . -o ../../build/appicon.png
package main

import (
	"flag"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math"
	"os"

	"golang.org/x/image/vector"
)

const size = 1024

type pt struct{ x, y float64 }

func hex(c uint32) color.NRGBA {
	return color.NRGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255}
}

func alpha(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(a * 255)
	return c
}

// fill rasterizes a closed path and composites src over dst.
func fill(dst draw.Image, src image.Image, path func(r *vector.Rasterizer)) {
	r := vector.NewRasterizer(size, size)
	path(r)
	r.ClosePath()
	r.Draw(dst, dst.Bounds(), src, image.Point{})
}

func solid(c color.NRGBA) image.Image { return image.NewUniform(c) }

func poly(pts ...pt) func(r *vector.Rasterizer) {
	return func(r *vector.Rasterizer) {
		r.MoveTo(float32(pts[0].x), float32(pts[0].y))
		for _, p := range pts[1:] {
			r.LineTo(float32(p.x), float32(p.y))
		}
	}
}

// roundedPoly is a polygon with each corner rounded by radius rad.
func roundedPoly(rad float64, pts ...pt) func(r *vector.Rasterizer) {
	return func(r *vector.Rasterizer) {
		n := len(pts)
		for i := range pts {
			prev, cur, next := pts[(i+n-1)%n], pts[i], pts[(i+1)%n]
			a := toward(cur, prev, rad)
			b := toward(cur, next, rad)
			if i == 0 {
				r.MoveTo(float32(a.x), float32(a.y))
			} else {
				r.LineTo(float32(a.x), float32(a.y))
			}
			r.QuadTo(float32(cur.x), float32(cur.y), float32(b.x), float32(b.y))
		}
	}
}

func toward(from, to pt, d float64) pt {
	dx, dy := to.x-from.x, to.y-from.y
	l := math.Hypot(dx, dy)
	d = math.Min(d, l/2)
	return pt{from.x + dx/l*d, from.y + dy/l*d}
}

func circle(c pt, rad float64) func(r *vector.Rasterizer) {
	return func(r *vector.Rasterizer) {
		const k = 0.5523 * 1
		r.MoveTo(float32(c.x+rad), float32(c.y))
		for i := 0; i < 4; i++ {
			a0 := float64(i) * math.Pi / 2
			a1 := a0 + math.Pi/2
			p0 := pt{c.x + rad*math.Cos(a0), c.y + rad*math.Sin(a0)}
			p1 := pt{c.x + rad*math.Cos(a1), c.y + rad*math.Sin(a1)}
			c0 := pt{p0.x - k*rad*math.Sin(a0), p0.y + k*rad*math.Cos(a0)}
			c1 := pt{p1.x + k*rad*math.Sin(a1), p1.y - k*rad*math.Cos(a1)}
			r.CubeTo(float32(c0.x), float32(c0.y), float32(c1.x), float32(c1.y), float32(p1.x), float32(p1.y))
		}
	}
}

// squircle approximates the macOS app-icon shape.
func squircle(x0, y0, x1, y1, rad float64) func(r *vector.Rasterizer) {
	return roundedPoly(rad*1.6, pt{x0, y0}, pt{x1, y0}, pt{x1, y1}, pt{x0, y1})
}

// gradient is a vertical two-colour gradient between y0 and y1.
func gradient(top, bottom color.NRGBA, y0, y1 float64) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		t := math.Max(0, math.Min(1, (float64(y)-y0)/(y1-y0)))
		c := color.NRGBA{
			uint8(float64(top.R) + t*(float64(bottom.R)-float64(top.R))),
			uint8(float64(top.G) + t*(float64(bottom.G)-float64(top.G))),
			uint8(float64(top.B) + t*(float64(bottom.B)-float64(top.B))),
			uint8(float64(top.A) + t*(float64(bottom.A)-float64(top.A))),
		}
		for x := 0; x < size; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

// transform rotates pts by deg around the origin, then moves them to at.
func transform(at pt, deg float64, pts ...pt) []pt {
	s, c := math.Sincos(deg * math.Pi / 180)
	out := make([]pt, len(pts))
	for i, p := range pts {
		out[i] = pt{at.x + p.x*c - p.y*s, at.y + p.x*s + p.y*c}
	}
	return out
}

func main() {
	out := flag.String("o", "appicon.png", "output PNG path")
	flag.Parse()

	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	// Background tile with a soft shadow, inside Apple's 824px icon grid.
	const x0, y0, x1, y1 = 100.0, 100.0, 924.0, 924.0
	for i := 6; i >= 1; i-- {
		d := float64(i) * 4
		fill(img, solid(alpha(hex(0x000000), 0.035)), squircle(x0-d/2, y0+d, x1+d/2, y1+d*1.6, 185))
	}
	fill(img, gradient(hex(0x2F4A3A), hex(0x15241C), y0, y1), squircle(x0, y0, x1, y1, 185))
	// Faint highlight along the top edge.
	fill(img, gradient(alpha(hex(0xFFFFFF), 0.10), alpha(hex(0xFFFFFF), 0), y0, y0+260), squircle(x0, y0, x1, y1, 185))

	// Isometric block.
	cx, cy, s := 470.0, 420.0, 215.0
	w := s * math.Cos(math.Pi/6)
	top, right := pt{cx, cy - s}, pt{cx + w, cy - s/2}
	mid, left := pt{cx, cy}, pt{cx - w, cy - s/2}
	bottom := pt{cx, cy + s}
	rightLow, leftLow := pt{cx + w, cy + s/2}, pt{cx - w, cy + s/2}

	fill(img, solid(hex(0xA8743F)), poly(left, mid, bottom, leftLow))
	fill(img, solid(hex(0x7E5530)), poly(mid, right, rightLow, bottom))
	fill(img, gradient(hex(0x8FD46A), hex(0x5DAE4A), top.y, mid.y), poly(top, right, mid, left))
	// Grass lip on the two side faces.
	lip := 34.0
	fill(img, solid(hex(0x5DAE4A)), poly(left, mid, pt{mid.x, mid.y + lip}, pt{left.x, left.y + lip}))
	fill(img, solid(hex(0x4A9640)), poly(mid, right, pt{right.x, right.y + lip}, pt{mid.x, mid.y + lip}))
	// Edge highlight where the faces meet.
	fill(img, solid(alpha(hex(0xFFFFFF), 0.18)), poly(pt{mid.x - 2, mid.y}, pt{mid.x + 2, mid.y}, pt{bottom.x + 2, bottom.y}, pt{bottom.x - 2, bottom.y}))

	// Name tag hanging from the block's corner by a string.
	tagAt, tagRot := pt{648, 690}, -24.0
	tw, th, point := 330.0, 178.0, 78.0
	outline := []pt{{-tw/2 + point, -th / 2}, {tw / 2, -th / 2}, {tw / 2, th / 2}, {-tw/2 + point, th / 2}, {-tw / 2, 0}}
	hole := transform(tagAt, tagRot, pt{-tw/2 + 52, 0})[0]

	shadow := transform(pt{tagAt.x + 16, tagAt.y + 22}, tagRot, outline...)
	fill(img, solid(alpha(hex(0x000000), 0.30)), roundedPoly(22, shadow...))
	fill(img, gradient(hex(0xFBF4E4), hex(0xEADBBE), tagAt.y-th, tagAt.y+th), roundedPoly(22, transform(tagAt, tagRot, outline...)...))
	fill(img, solid(hex(0x1B2E23)), circle(hole, 19))
	// String from the block's lower-right corner to the tag's hole.
	anchor := pt{rightLow.x - 18, rightLow.y - 2}
	sw := 7.0
	fill(img, solid(hex(0xE9DDC4)), poly(
		pt{anchor.x - sw/2, anchor.y}, pt{anchor.x + sw/2, anchor.y},
		pt{hole.x + sw/2, hole.y}, pt{hole.x - sw/2, hole.y}))

	fill(img, solid(hex(0xE9DDC4)), circle(pt{anchor.x, anchor.y}, 9))
	fill(img, solid(hex(0xE9DDC4)), circle(hole, 8))

	// Two "key: value" lines on the tag.
	for i, line := range []struct{ key, val float64 }{{70, 110}, {48, 140}} {
		y := -28.0 + float64(i)*56
		kx := -tw/2 + point + 18
		fill(img, solid(hex(0x3F7F45)), roundedPoly(9, transform(tagAt, tagRot,
			pt{kx, y - 10}, pt{kx + line.key, y - 10}, pt{kx + line.key, y + 10}, pt{kx, y + 10})...))
		vx := kx + line.key + 18
		fill(img, solid(hex(0xB59C74)), roundedPoly(9, transform(tagAt, tagRot,
			pt{vx, y - 10}, pt{vx + line.val, y - 10}, pt{vx + line.val, y + 10}, pt{vx, y + 10})...))
	}

	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
