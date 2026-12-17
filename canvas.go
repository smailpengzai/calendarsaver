package main

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// Canvas is an opaque RGBA drawing surface.
type Canvas struct {
	W, H int
	Pix  []byte
	img  *image.RGBA
}

func NewCanvas(w, h int) *Canvas {
	c := &Canvas{W: w, H: h, Pix: make([]byte, w*h*4)}
	c.img = &image.RGBA{Pix: c.Pix, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}
	return c
}

func clamp8(v float64) byte {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return byte(v + 0.5)
}

// blend composites a straight (non-premultiplied) colour over the canvas.
func (c *Canvas) blend(x, y int, r, g, b, a float64) {
	if a <= 0.0001 || x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	if a > 1 {
		a = 1
	}
	i := (y*c.W + x) * 4
	ia := 1 - a
	c.Pix[i] = clamp8(float64(c.Pix[i])*ia + r*a)
	c.Pix[i+1] = clamp8(float64(c.Pix[i+1])*ia + g*a)
	c.Pix[i+2] = clamp8(float64(c.Pix[i+2])*ia + b*a)
	c.Pix[i+3] = 255
}

func (c *Canvas) setPx(x, y int, r, g, b byte) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	i := (y*c.W + x) * 4
	c.Pix[i], c.Pix[i+1], c.Pix[i+2], c.Pix[i+3] = r, g, b, 255
}

func (c *Canvas) FillRect(x0, y0, x1, y1 float64, col color.RGBA) {
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > float64(c.W) {
		x1 = float64(c.W)
	}
	if y1 > float64(c.H) {
		y1 = float64(c.H)
	}
	a := float64(col.A) / 255
	for y := int(math.Floor(y0)); y < int(math.Ceil(y1)); y++ {
		for x := int(math.Floor(x0)); x < int(math.Ceil(x1)); x++ {
			c.blend(x, y, float64(col.R), float64(col.G), float64(col.B), a)
		}
	}
}

func (c *Canvas) FillCircle(cx, cy, r float64, col color.RGBA) {
	a := float64(col.A) / 255
	x0 := int(math.Floor(cx-r)) - 1
	x1 := int(math.Ceil(cx+r)) + 1
	y0 := int(math.Floor(cy-r)) - 1
	y1 := int(math.Ceil(cy+r)) + 1
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			cov := r - d + 0.5
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			c.blend(x, y, float64(col.R), float64(col.G), float64(col.B), a*cov)
		}
	}
}

// Line draws a thick line segment with round caps.
func (c *Canvas) Line(x0, y0, x1, y1, w float64, col color.RGBA) {
	a := float64(col.A) / 255
	hw := w / 2
	minx := int(math.Floor(math.Min(x0, x1)-hw)) - 1
	maxx := int(math.Ceil(math.Max(x0, x1)+hw)) + 1
	miny := int(math.Floor(math.Min(y0, y1)-hw)) - 1
	maxy := int(math.Ceil(math.Max(y0, y1)+hw)) + 1
	dx, dy := x1-x0, y1-y0
	l2 := dx*dx + dy*dy
	for y := miny; y <= maxy; y++ {
		for x := minx; x <= maxx; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			t := 0.0
			if l2 > 0 {
				t = ((px-x0)*dx + (py-y0)*dy) / l2
			}
			if t < 0 {
				t = 0
			}
			if t > 1 {
				t = 1
			}
			ex, ey := x0+t*dx, y0+t*dy
			d := math.Hypot(px-ex, py-ey)
			cov := hw - d + 0.5
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			c.blend(x, y, float64(col.R), float64(col.G), float64(col.B), a*cov)
		}
	}
}

// roundRectSDF returns the signed distance to a rounded rectangle border.
func roundRectSDF(px, py, x0, y0, x1, y1, r float64) float64 {
	cx := (x0 + x1) / 2
	cy := (y0 + y1) / 2
	hw := (x1-x0)/2 - r
	hh := (y1-y0)/2 - r
	qx := math.Abs(px-cx) - hw
	qy := math.Abs(py-cy) - hh
	ax := math.Max(qx, 0)
	ay := math.Max(qy, 0)
	return math.Hypot(ax, ay) + math.Min(math.Max(qx, qy), 0) - r
}

func (c *Canvas) FillRoundRect(x0, y0, x1, y1, r float64, col color.RGBA) {
	a := float64(col.A) / 255
	for y := int(math.Floor(y0)) - 1; y <= int(math.Ceil(y1))+1; y++ {
		for x := int(math.Floor(x0)) - 1; x <= int(math.Ceil(x1))+1; x++ {
			d := roundRectSDF(float64(x)+0.5, float64(y)+0.5, x0, y0, x1, y1, r)
			cov := 0.5 - d
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			c.blend(x, y, float64(col.R), float64(col.G), float64(col.B), a*cov)
		}
	}
}

func (c *Canvas) StrokeRoundRect(x0, y0, x1, y1, r, w float64, col color.RGBA) {
	a := float64(col.A) / 255
	for y := int(math.Floor(y0)) - 2; y <= int(math.Ceil(y1))+2; y++ {
		for x := int(math.Floor(x0)) - 2; x <= int(math.Ceil(x1))+2; x++ {
			d := roundRectSDF(float64(x)+0.5, float64(y)+0.5, x0, y0, x1, y1, r)
			cov := 0.5 - (math.Abs(d) - w/2)
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			c.blend(x, y, float64(col.R), float64(col.G), float64(col.B), a*cov)
		}
	}
}

// Text draws s with its baseline at (x, y).
func (c *Canvas) Text(x, y float64, s string, face font.Face, col color.RGBA) {
	d := &font.Drawer{
		Dst:  c.img,
		Src:  image.NewUniform(color.NRGBA{col.R, col.G, col.B, col.A}),
		Face: face,
		Dot:  fixed.Point26_6{X: fixed.Int26_6(x * 64), Y: fixed.Int26_6(y * 64)},
	}
	d.DrawString(s)
}

func (c *Canvas) Measure(s string, face font.Face) int {
	return font.MeasureString(face, s).Ceil()
}

func (c *Canvas) TextCenter(cx, y float64, s string, face font.Face, col color.RGBA) {
	w := c.Measure(s, face)
	c.Text(cx-float64(w)/2, y, s, face, col)
}

func (c *Canvas) TextRight(rx, y float64, s string, face font.Face, col color.RGBA) {
	w := c.Measure(s, face)
	c.Text(rx-float64(w), y, s, face, col)
}
