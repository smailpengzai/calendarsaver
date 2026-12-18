package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// saverTTY is the virtual console watched for login sessions and taken over
// by the saver. Kept as a variable so tests can point it elsewhere.
var saverTTY = "/dev/tty1"

func main() {
	fbPath := flag.String("fb", "/dev/fb0", "framebuffer device")
	ttyPath := flag.String("tty", "/dev/tty1", "virtual console device watched for login sessions")
	lat := flag.String("lat", "", "latitude (empty = detect from public egress IP)")
	lon := flag.String("lon", "", "longitude (empty = detect from public egress IP)")
	city := flag.String("city", "", "city name (empty = detect from public egress IP)")
	fontReg := flag.String("font", "", "path to regular CJK font (default: auto-detect)")
	fontBold := flag.String("font-bold", "", "path to bold CJK font (default: auto-detect)")
	tz := flag.String("tz", "", "IANA time zone for the clock, e.g. Asia/Shanghai (default: follow the host)")
	idle := flag.Duration("idle", 20*time.Second, "idle time before the saver appears")
	debug := flag.Bool("debug", false, "log input events and lifecycle")
	preview := flag.String("preview", "", "render one frame to this PNG path and exit (no framebuffer/input)")
	previewHour := flag.Int("preview-hour", -1, "override hour for preview (0-23)")
	previewW := flag.Int("preview-w", 1366, "width for -preview")
	previewH := flag.Int("preview-h", 768, "height for -preview")
	flag.Parse()

	saverTTY = *ttyPath
	tzName = *tz
	reloadLocalZone()

	if *preview != "" {
		previewFrame(*preview, *previewHour, *previewW, *previewH, *fontReg, *fontBold)
		return
	}
	if *debug {
		log.Printf("tz: %s", time.Now().Format("2006-01-02 15:04:05 MST -0700"))
	}

	// One shared termination flag.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	term := make(chan struct{})
	var once sync.Once
	go func() {
		<-sig
		once.Do(func() { close(term) })
	}()

	st, err := OpenInput(*debug)
	if err != nil {
		log.Printf("input: %v (running without input watch)", err)
	}
	if st != nil {
		defer st.Close()
	}

	manualLoc := *lat != "" && *lon != ""

	for {
		if !waitIdle(st, term, *idle, *debug) {
			return
		}
		if st != nil {
			st.TakeOver()
		}
		// Re-read the host zone: the daemon may outlive a time zone change.
		reloadLocalZone()
		runSaver(*fbPath, *lat, *lon, *city, manualLoc, *fontReg, *fontBold, st, term, *debug)
		if st != nil {
			st.Release()
			// Ignore the activity that dismissed the saver, then require a
			// fresh idle period before showing it again.
			st.ResetActivity()
		} else {
			return
		}
		select {
		case <-term:
			return
		default:
		}
	}
}

// waitIdle polls the activity counter until no event has arrived for quiet.
func waitIdle(st *InputState, term <-chan struct{}, quiet time.Duration, debug bool) bool {
	if st == nil {
		t := time.NewTimer(quiet)
		defer t.Stop()
		select {
		case <-t.C:
			return true
		case <-term:
			return false
		}
	}
	// Start from a clean slate: anything pending is "now", not idle time.
	st.ResetActivity()
	last := uint64(0)
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	quietSince := time.Now()
	loggedIn := false
	for {
		select {
		case <-term:
			return false
		case <-tick.C:
			// Never take the console over while a user is logged in on the
			// console tty: the saver must only appear after logout / at the
			// login prompt.
			if active := consoleSessionActive(saverTTY); active {
				if !loggedIn && debug {
					log.Printf("console: %s login session active, saver suppressed", saverTTY)
				}
				loggedIn = true
				quietSince = time.Now()
				st.ResetActivity()
				last = 0
				continue
			}
			if loggedIn {
				loggedIn = false
				quietSince = time.Now()
				st.ResetActivity()
				last = 0
				if debug {
					log.Printf("console: no login session on %s, idle countdown starts", saverTTY)
				}
				continue
			}
			cur := st.Activity()
			if cur != last {
				last = cur
				quietSince = time.Now()
				if debug {
					log.Printf("activity: %d", cur)
				}
				continue
			}
			if time.Since(quietSince) >= quiet {
				if debug {
					log.Printf("idle reached after %s", quiet)
				}
				return true
			}
		}
	}
}

// runSaver draws frames until input activity or termination arrives.
func runSaver(fbPath, lat, lon, city string, manualLoc bool, fontReg, fontBold string, st *InputState, term <-chan struct{}, debug bool) {
	fb, err := OpenFB(fbPath)
	if err != nil {
		log.Printf("open fb %s: %v", fbPath, err)
		return
	}
	defer fb.Close()

	scale := setUIScale(fb.W, fb.H)
	fonts, err := LoadFonts(scale, fontReg, fontBold)
	if err != nil {
		log.Printf("fonts: %v", err)
		return
	}
	defer fonts.Close()
	if debug {
		log.Printf("display: %dx%d bpp=%d stride=%d scale=%.2f", fb.W, fb.H, fb.BPP, fb.Stride, scale)
	}

	// Weather: fixed coordinates if supplied, otherwise follow the public
	// egress IP (a laptop moving networks gets a new city automatically).
	var curLat, curLon, curCity string
	var geo *GeoService
	var wth *WeatherService
	startWeather := func() {
		if curCity == "" {
			curCity = curLat + "," + curLon
		}
		wth = NewWeatherService(curLat, curLon, curCity)
		wth.Start()
	}
	stopWeather := func() {
		if wth != nil {
			wth.Close()
			wth = nil
		}
	}
	// currentWeather is nil-safe: before the first location resolves there is
	// no service yet, so the panel just shows "waiting" instead of crashing.
	currentWeather := func() Weather {
		if wth == nil {
			return Weather{City: "定位中", Err: "locating"}
		}
		return wth.Get()
	}
	if manualLoc {
		curLat, curLon, curCity = lat, lon, city
		if curCity == "" {
			curCity = "本地"
		}
		startWeather()
	} else {
		geo = NewGeoService(debug)
		geo.Start()
		defer geo.Close()
	}
	defer stopWeather()

	photos := NewPhotoService(fb.W, fb.H)
	photos.Start()
	defer photos.Close()

	hol := NewHolidayService(debug)
	hol.Start()
	defer hol.Close()

	c := NewCanvas(fb.W, fb.H)

	// Remember the counter value at entry: any increase means the user is
	// back, no matter which device produced it.
	base := uint64(0)
	if st != nil {
		base = st.Activity()
	}

	// 5 fps is plenty for a drifting background and keeps CPU low.
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	start := time.Now()
	for {
		select {
		case <-term:
			return
		case <-ticker.C:
			if st != nil && st.Activity() != base {
				if debug {
					log.Printf("input activity detected, leaving saver")
				}
				return
			}
			if geo != nil {
				if loc, ok := geo.Get(); ok {
					if loc.Lat != curLat || loc.Lon != curLon || loc.City != curCity {
						if debug {
							log.Printf("geo: weather location -> %s (%s,%s)", loc.City, loc.Lat, loc.Lon)
						}
						stopWeather()
						curLat, curLon, curCity = loc.Lat, loc.Lon, loc.City
						startWeather()
					}
				}
			}
			now := time.Now()
			p := paletteAt(now)
			photo := photos.Get()
			if photo != nil {
				if p.Panel.A < 190 {
					p.Panel.A = 190
				}
				if p.Edge.A < 90 {
					p.Edge.A = 90
				}
			}
			drawBackground(c, p, time.Since(start).Seconds(), photo)
			drawLayout(c, fb.W, fb.H, now, currentWeather(), p, fonts, hol)
			if err := fb.Blit(c); err != nil {
				log.Printf("blit: %v", err)
				return
			}
		}
	}
}

// drawLayout places the clock, calendar and weather panels.
func drawLayout(c *Canvas, W, H int, now time.Time, w Weather, p Palette, f *Fonts, hol *HolidayService) {
	fw, fh := float64(W), float64(H)
	pad := fw * 0.055
	top := fh * 0.09

	drawClock(c, pad, top, now, p, f, hol)

	ww := fw * 0.30
	if ww < S(300) {
		ww = S(300)
	}
	wh := fh * 0.38
	if wh < S(270) {
		wh = S(270)
	}
	wx := fw - pad - ww
	wy := top - S(12)
	if wy < S(24) {
		wy = S(24)
	}
	drawWeather(c, wx, wy, ww, wh, w, p, f)

	// Calendar occupies the lower-left region, ending before the weather card.
	calW := wx - pad - S(24)
	if calW < S(620) {
		calW = S(620)
	}
	calH := fh * 0.53
	calX := pad
	calY := fh - pad - calH
	drawCalendar(c, calX, calY, calW, calH, now, p, f, hol)
}
