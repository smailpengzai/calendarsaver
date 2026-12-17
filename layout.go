package main

import "math"

// uiScale is the global UI scale factor derived from the framebuffer size.
// 1.0 corresponds to the original 1366x768 design; fonts and fixed pixel
// offsets are multiplied by this value so the layout looks right on small,
// large and 4:3/16:10 screens alike.
var uiScale = 1.0

// setUIScale computes the scale factor from the framebuffer dimensions.
func setUIScale(w, h int) float64 {
	if w <= 0 || h <= 0 {
		uiScale = 1
		return uiScale
	}
	sx := float64(w) / 1366.0
	sy := float64(h) / 768.0
	s := math.Min(sx, sy)
	if s < 0.4 {
		s = 0.4
	}
	if s > 4 {
		s = 4
	}
	uiScale = s
	return s
}

// S scales a design pixel value to the current screen size.
func S(v float64) float64 { return v * uiScale }
