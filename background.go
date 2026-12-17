package main

import (
	"image"
	"image/color"
	"math"
	"time"
)

// Palette describes a full background look for one part of the day.
type Palette struct {
	Name   string
	Top    [3]float64 // gradient top colour
	Bot    [3]float64 // gradient bottom colour
	Blobs  [][3]float64
	Ink    color.RGBA // primary text
	Sub    color.RGBA // secondary text
	Panel  color.RGBA // card fill
	Edge   color.RGBA // card border
	Accent color.RGBA
}

func rgb(r, g, b float64) [3]float64 { return [3]float64{r, g, b} }

var palettes = []struct {
	from, to float64 // hour range [from, to)
	p        Palette
}{
	{5, 8, Palette{
		Name: "dawn",
		Top:  rgb(38, 42, 92), Bot: rgb(232, 128, 106),
		Blobs:  [][3]float64{rgb(255, 176, 120), rgb(180, 120, 200), rgb(90, 110, 190)},
		Ink:    color.RGBA{255, 250, 246, 255},
		Sub:    color.RGBA{255, 238, 228, 190},
		Panel:  color.RGBA{18, 20, 44, 120},
		Edge:   color.RGBA{255, 220, 200, 60},
		Accent: color.RGBA{255, 190, 140, 255},
	}},
	{8, 12, Palette{
		Name: "morning",
		Top:  rgb(46, 108, 168), Bot: rgb(148, 206, 226),
		Blobs:  [][3]float64{rgb(255, 236, 170), rgb(120, 200, 235), rgb(70, 140, 210)},
		Ink:    color.RGBA{252, 253, 255, 255},
		Sub:    color.RGBA{236, 246, 255, 200},
		Panel:  color.RGBA{10, 34, 58, 110},
		Edge:   color.RGBA{220, 242, 255, 60},
		Accent: color.RGBA{255, 232, 150, 255},
	}},
	{12, 17, Palette{
		Name: "day",
		Top:  rgb(32, 96, 156), Bot: rgb(120, 190, 214),
		Blobs:  [][3]float64{rgb(255, 244, 196), rgb(96, 190, 230), rgb(40, 120, 190)},
		Ink:    color.RGBA{252, 254, 255, 255},
		Sub:    color.RGBA{232, 245, 255, 195},
		Panel:  color.RGBA{8, 30, 54, 105},
		Edge:   color.RGBA{210, 238, 255, 55},
		Accent: color.RGBA{255, 226, 130, 255},
	}},
	{17, 20, Palette{
		Name: "sunset",
		Top:  rgb(58, 36, 96), Bot: rgb(242, 138, 88),
		Blobs:  [][3]float64{rgb(255, 150, 96), rgb(226, 96, 130), rgb(120, 70, 170)},
		Ink:    color.RGBA{255, 248, 242, 255},
		Sub:    color.RGBA{255, 228, 212, 190},
		Panel:  color.RGBA{30, 14, 34, 120},
		Edge:   color.RGBA{255, 200, 170, 65},
		Accent: color.RGBA{255, 172, 96, 255},
	}},
	{20, 23, Palette{
		Name: "night",
		Top:  rgb(12, 16, 42), Bot: rgb(46, 56, 104),
		Blobs:  [][3]float64{rgb(90, 110, 200), rgb(60, 70, 150), rgb(130, 100, 190)},
		Ink:    color.RGBA{238, 242, 255, 255},
		Sub:    color.RGBA{196, 208, 240, 180},
		Panel:  color.RGBA{8, 10, 26, 140},
		Edge:   color.RGBA{170, 190, 255, 50},
		Accent: color.RGBA{150, 176, 255, 255},
	}},
	{23, 5, Palette{
		Name: "deepnight",
		Top:  rgb(6, 8, 24), Bot: rgb(28, 32, 66),
		Blobs:  [][3]float64{rgb(70, 86, 170), rgb(40, 50, 110), rgb(96, 76, 160)},
		Ink:    color.RGBA{226, 232, 250, 255},
		Sub:    color.RGBA{170, 182, 216, 170},
		Panel:  color.RGBA{4, 6, 18, 150},
		Edge:   color.RGBA{140, 160, 230, 45},
		Accent: color.RGBA{130, 156, 240, 255},
	}},
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }
func lerp3(a, b [3]float64, t float64) [3]float64 {
	return rgb(lerp(a[0], b[0], t), lerp(a[1], b[1], t), lerp(a[2], b[2], t))
}
func lerpC(a, b color.RGBA, t float64) color.RGBA {
	return color.RGBA{
		uint8(lerp(float64(a.R), float64(b.R), t)),
		uint8(lerp(float64(a.G), float64(b.G), t)),
		uint8(lerp(float64(a.B), float64(b.B), t)),
		uint8(lerp(float64(a.A), float64(b.A), t)),
	}
}

// paletteAt picks and interpolates the palette for the current clock time so
// that the background glides between looks instead of snapping.
func paletteAt(t time.Time) Palette {
	h := float64(t.Hour()) + float64(t.Minute())/60
	idx := 0
	for i, p := range palettes {
		if p.from <= p.to {
			if h >= p.from && h < p.to {
				idx = i
			}
		} else { // wraps midnight
			if h >= p.from || h < p.to {
				idx = i
			}
		}
	}
	cur := palettes[idx]
	nxt := palettes[(idx+1)%len(palettes)]

	// Blend over the last 40 minutes of the window.
	span := cur.to - cur.from
	if span <= 0 {
		span += 24
	}
	rel := h - cur.from
	if rel < 0 {
		rel += 24
	}
	blend := 0.0
	if span > 0 && rel > span-0.66 {
		blend = (rel - (span - 0.66)) / 0.66
	}
	if blend <= 0 {
		return cur.p
	}
	if blend > 1 {
		blend = 1
	}
	out := cur.p
	out.Top = lerp3(cur.p.Top, nxt.p.Top, blend)
	out.Bot = lerp3(cur.p.Bot, nxt.p.Bot, blend)
	out.Ink = lerpC(cur.p.Ink, nxt.p.Ink, blend)
	out.Sub = lerpC(cur.p.Sub, nxt.p.Sub, blend)
	out.Panel = lerpC(cur.p.Panel, nxt.p.Panel, blend)
	out.Edge = lerpC(cur.p.Edge, nxt.p.Edge, blend)
	out.Accent = lerpC(cur.p.Accent, nxt.p.Accent, blend)
	for i := range out.Blobs {
		j := i % len(nxt.p.Blobs)
		out.Blobs[i] = lerp3(cur.p.Blobs[i%len(cur.p.Blobs)], nxt.p.Blobs[j], blend)
	}
	return out
}

type blob struct {
	cx, cy float64 // relative 0..1 centre
	rx, ry float64 // relative radius
	sx, sy float64 // drift speed
	px, py float64 // phase
	phase  float64
}

var blobs = []blob{
	{cx: 0.18, cy: 0.22, rx: 0.52, ry: 0.44, sx: 0.031, sy: 0.024, px: 0.0},
	{cx: 0.82, cy: 0.30, rx: 0.46, ry: 0.40, sx: -0.026, sy: 0.030, px: 1.7},
	{cx: 0.50, cy: 0.86, rx: 0.58, ry: 0.46, sx: 0.022, sy: -0.019, px: 3.1},
	{cx: 0.24, cy: 0.72, rx: 0.38, ry: 0.34, sx: -0.034, sy: -0.026, px: 4.6},
}

// drawBackground paints the animated gradient plus drifting colour blobs.
// When photo is non-nil it is drawn first and the gradient becomes a tinted
// overlay so the clock and cards stay readable.
func drawBackground(c *Canvas, p Palette, t float64, photo *image.RGBA) {
	w, h := float64(c.W), float64(c.H)

	if photo != nil {
		drawPhoto(c, photo)
		// Gradient veil: stronger at the top-left where text sits.
		for y := 0; y < c.H; y++ {
			fy := float64(y) / float64(c.H-1)
			fy = fy * fy * (3 - 2*fy)
			col := lerp3(p.Top, p.Bot, fy)
			for x := 0; x < c.W; x++ {
				fx := float64(x) / float64(c.W-1)
				// darker to the top-left, lighter bottom-right
				a := 0.46 + 0.22*fx - 0.10*fy
				if a < 0.25 {
					a = 0.25
				}
				i := (y*c.W + x) * 4
				c.Pix[i] = clamp8(float64(c.Pix[i])*(1-a) + col[0]*a)
				c.Pix[i+1] = clamp8(float64(c.Pix[i+1])*(1-a) + col[1]*a)
				c.Pix[i+2] = clamp8(float64(c.Pix[i+2])*(1-a) + col[2]*a)
			}
		}
		drawVignette(c)
		return
	}

	// Base vertical gradient, two stops blended per row.
	for y := 0; y < c.H; y++ {
		f := float64(y) / float64(c.H-1)
		// ease the gradient so the horizon is soft
		f = f * f * (3 - 2*f)
		col := lerp3(p.Top, p.Bot, f)
		for x := 0; x < c.W; x++ {
			c.setPx(x, y, byte(col[0]), byte(col[1]), byte(col[2]))
		}
	}

	// Additive blobs. Computed at quarter resolution then bilinearly upscaled
	// for speed on a 1366x768 framebuffer.
	const q = 4
	qw, qh := c.W/q+1, c.H/q+1
	buf := make([][3]float64, qw*qh)
	for i := range buf {
		buf[i] = lerp3(p.Top, p.Bot, float64((i/qw)*q)/h)
	}

	for bi, b := range blobs {
		col := p.Blobs[bi%len(p.Blobs)]
		cx := (b.cx + 0.10*math.Sin(t*b.sx*6.283+b.px)) * w
		cy := (b.cy + 0.08*math.Cos(t*b.sy*6.283+b.py)) * h
		rx := b.rx * w * (1 + 0.06*math.Sin(t*0.21+b.px))
		ry := b.ry * h * (1 + 0.06*math.Cos(t*0.17+b.py))
		inv := 1 / (rx * rx)
		invy := 1 / (ry * ry)
		x0 := int(math.Max(0, (cx-rx*2)/q))
		x1 := int(math.Min(float64(qw-1), (cx+rx*2)/q))
		y0 := int(math.Max(0, (cy-ry*2)/q))
		y1 := int(math.Min(float64(qh-1), (cy+ry*2)/q))
		for qy := y0; qy <= y1; qy++ {
			dy := float64(qy*q) - cy
			for qx := x0; qx <= x1; qx++ {
				dx := float64(qx*q) - cx
				d := dx*dx*inv + dy*dy*invy
				if d > 2.2 {
					continue
				}
				a := 0.42 * math.Exp(-d*1.55)
				o := qy*qw + qx
				buf[o][0] += col[0] * a
				buf[o][1] += col[1] * a
				buf[o][2] += col[2] * a
			}
		}
	}

	// Bilinear upsample the quarter-res buffer.
	for y := 0; y < c.H; y++ {
		fy := float64(y) / q
		y0 := int(fy)
		if y0 >= qh-1 {
			y0 = qh - 2
		}
		ty := fy - float64(y0)
		for x := 0; x < c.W; x++ {
			fx := float64(x) / q
			x0 := int(fx)
			if x0 >= qw-1 {
				x0 = qw - 2
			}
			tx := fx - float64(x0)
			i00 := y0*qw + x0
			i10 := i00 + 1
			i01 := i00 + qw
			i11 := i01 + 1
			var r, g, bl float64
			for k := 0; k < 3; k++ {
				a := buf[i00][k]*(1-tx) + buf[i10][k]*tx
				b2 := buf[i01][k]*(1-tx) + buf[i11][k]*tx
				v := a*(1-ty) + b2*ty
				switch k {
				case 0:
					r = v
				case 1:
					g = v
				case 2:
					bl = v
				}
			}
			c.setPx(x, y, clamp8(r), clamp8(g), clamp8(bl))
		}
	}

	drawVignette(c)
}

// drawVignette darkens the corners for depth.
func drawVignette(c *Canvas) {
	w, h := float64(c.W), float64(c.H)
	cx, cy := w/2, h/2
	maxd := math.Hypot(cx, cy)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy) / maxd
			if d < 0.55 {
				continue
			}
			f := (d - 0.55) / 0.45
			a := 0.38 * f * f
			i := (y*c.W + x) * 4
			c.Pix[i] = clamp8(float64(c.Pix[i]) * (1 - a))
			c.Pix[i+1] = clamp8(float64(c.Pix[i+1]) * (1 - a))
			c.Pix[i+2] = clamp8(float64(c.Pix[i+2]) * (1 - a))
		}
	}
}
