package main

import "image"

// drawPhoto blits the pre-scaled RGBA photo onto the canvas. If the photo
// still differs in size (e.g. stale scale), nearest-neighbour fits it so the
// frame never shows an unfilled band.
func drawPhoto(c *Canvas, src *image.RGBA) {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw == 0 || sh == 0 {
		return
	}
	for y := 0; y < c.H; y++ {
		sy := y * sh / c.H
		if sy >= sh {
			sy = sh - 1
		}
		for x := 0; x < c.W; x++ {
			sx := x * sw / c.W
			if sx >= sw {
				sx = sw - 1
			}
			si := src.PixOffset(b.Min.X+sx, b.Min.Y+sy)
			di := (y*c.W + x) * 4
			c.Pix[di] = src.Pix[si]
			c.Pix[di+1] = src.Pix[si+1]
			c.Pix[di+2] = src.Pix[si+2]
			c.Pix[di+3] = 255
		}
	}
}
