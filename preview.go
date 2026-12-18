package main

import (
	"image"
	"image/png"
	"log"
	"os"
	"time"
)

// previewFrame renders one frame of the given size to a PNG for offline
// inspection (defaults to the original 1366x768 design size).
func previewFrame(out string, hour, W, H int, fontReg, fontBold string) {
	if W <= 0 || H <= 0 {
		W, H = 1366, 768
	}
	scale := setUIScale(W, H)
	c := NewCanvas(W, H)
	now := time.Now()
	if hour >= 0 && hour <= 23 {
		now = time.Date(now.Year(), now.Month(), now.Day(), hour, 32, 8, 0, now.Location())
	}
	fonts, err := LoadFonts(scale, fontReg, fontBold)
	if err != nil {
		log.Fatalf("fonts: %v", err)
	}
	defer fonts.Close()
	p := paletteAt(now)
	drawBackground(c, p, 12.0, nil)

	// synthetic weather for the preview
	w := Weather{
		OK: true, Temp: 14, Feels: 12, Text: "晴间多云", Icon: "suncloud",
		Humidity: 58, Wind: 11, High: 17, Low: 6, City: "上海",
		Sunrise: "06:42", Sunset: "16:58", Updated: now,
	}
	// Preview stays offline: pass nil so only lunar labels are drawn.
	drawLayout(c, W, H, now, w, p, fonts, nil)

	img := image.NewRGBA(image.Rect(0, 0, W, H))
	copy(img.Pix, c.Pix)
	f, err := os.Create(out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
