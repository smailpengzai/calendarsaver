package main

import (
	"os"
	"path/filepath"
)

// fbconBind toggles the framebuffer console driver binding to the vt. When
// unbound the kernel no longer paints text (getty, kernel messages) over our
// framebuffer output.
func fbconBind(bind bool) bool {
	targets, _ := filepath.Glob("/sys/class/vtconsole/vtcon*")
	changed := false
	val := "1"
	if !bind {
		val = "0"
	}
	for _, d := range targets {
		name, err := os.ReadFile(filepath.Join(d, "name"))
		if err != nil {
			continue
		}
		if !contains(string(name), "frame buffer") {
			continue
		}
		if err := os.WriteFile(filepath.Join(d, "bind"), []byte(val), 0); err != nil {
			continue
		}
		changed = true
	}
	return changed
}
