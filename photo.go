package main

import (
	"bytes"
	"image"
	"image/jpeg"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	xdraw "golang.org/x/image/draw"
)

// PhotoService downloads a random photo once per hour and keeps a scaled
// version ready for the framebuffer. Rendering is decoupled from fetching so
// a slow network never blocks the clock.
type PhotoService struct {
	mu        sync.RWMutex
	scaled    *image.RGBA // 1366x768 (or whatever size requested)
	fetching  bool
	client    *http.Client
	urlFormat string
	targetW   int
	targetH   int
	stop      chan struct{}
	lastOK    bool
	lastErr   string
}

func NewPhotoService(w, h int) *PhotoService {
	return &PhotoService{
		client:    &http.Client{Timeout: 30 * time.Second},
		urlFormat: "https://picsum.photos/%d/%d",
		targetW:   w,
		targetH:   h,
		stop:      make(chan struct{}),
	}
}

// Start fetches immediately, then every hour at minute 0 (with a retry if the
// fetch fails).
func (p *PhotoService) Start() {
	go func() {
		p.fetch()
		// Align refreshes with the top of each hour; retry every 5 min on
		// failure.
		for {
			now := time.Now()
			next := now.Truncate(time.Hour).Add(time.Hour)
			wait := time.Until(next)
			if wait > time.Hour {
				wait = time.Hour
			}
			t := time.NewTimer(wait)
			select {
			case <-t.C:
				p.fetch()
			case <-p.stop:
				t.Stop()
				return
			}
			// If the last attempt failed, retry sooner than the next hour.
			p.mu.RLock()
			ok := p.lastOK
			p.mu.RUnlock()
			if !ok {
				t2 := time.NewTimer(5 * time.Minute)
				select {
				case <-t2.C:
					p.fetch()
				case <-p.stop:
					t2.Stop()
					return
				}
			}
		}
	}()
}

func (p *PhotoService) Close() { close(p.stop) }

// Get returns the current scaled background photo, or nil if none is ready.
func (p *PhotoService) Get() *image.RGBA {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.scaled
}

func (p *PhotoService) fetch() {
	p.mu.Lock()
	if p.fetching {
		p.mu.Unlock()
		return
	}
	p.fetching = true
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		p.fetching = false
		p.mu.Unlock()
	}()

	// Request the same dimensions as the screen. Picsum resolves this to a
	// 3840x2160 image if you ask for that size, but fetching the exact screen
	// size keeps the download small and decoding fast.
	url := "https://picsum.photos/3840/2160"
	resp, err := p.client.Get(url)
	if err != nil {
		p.fail(err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		p.fail(io.ErrUnexpectedEOF)
		return
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		p.fail(err)
		return
	}
	src, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		p.fail(err)
		return
	}

	// Pre-scale to the screen with CatmullRom, cover-cropping the source so
	// the picture keeps its aspect ratio on any display shape.
	dst := image.NewRGBA(image.Rect(0, 0, p.targetW, p.targetH))
	crop := coverCrop(src.Bounds(), p.targetW, p.targetH)
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, crop, xdraw.Over, nil)

	p.mu.Lock()
	p.scaled = dst
	p.lastOK = true
	p.lastErr = ""
	p.mu.Unlock()
}

func (p *PhotoService) fail(err error) {
	p.mu.Lock()
	p.lastOK = false
	p.lastErr = err.Error()
	p.mu.Unlock()
	log.Printf("photo fetch failed: %v", err)
}

// coverCrop returns the largest centred sub-rectangle of src with the target
// aspect ratio, so scaling it into the destination does not distort the photo.
func coverCrop(src image.Rectangle, tw, th int) image.Rectangle {
	sw, sh := src.Dx(), src.Dy()
	if sw <= 0 || sh <= 0 || tw <= 0 || th <= 0 {
		return src
	}
	srcAspect := float64(sw) / float64(sh)
	dstAspect := float64(tw) / float64(th)
	if srcAspect > dstAspect {
		// Source is wider: crop left/right.
		nw := int(float64(sh) * dstAspect)
		if nw > sw {
			nw = sw
		}
		x0 := src.Min.X + (sw-nw)/2
		return image.Rect(x0, src.Min.Y, x0+nw, src.Max.Y)
	}
	// Source is taller: crop top/bottom.
	nh := int(float64(sw) / dstAspect)
	if nh > sh {
		nh = sh
	}
	y0 := src.Min.Y + (sh-nh)/2
	return image.Rect(src.Min.X, y0, src.Max.X, y0+nh)
}
