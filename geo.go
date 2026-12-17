package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// GeoLoc is the rough location derived from the machine's public egress IP.
// A laptop moving between networks will pick up a new location on refresh.
type GeoLoc struct {
	Lat  string
	Lon  string
	City string
	IP   string
}

// GeoService resolves the public IP location and refreshes it periodically.
type GeoService struct {
	mu      sync.RWMutex
	cur     GeoLoc
	ok      bool
	lastErr string
	client  *http.Client
	stop    chan struct{}
	debug   bool
}

func NewGeoService(debug bool) *GeoService {
	return &GeoService{
		client: &http.Client{Timeout: 8 * time.Second},
		stop:   make(chan struct{}),
		debug:  debug,
	}
}

func (g *GeoService) Get() (GeoLoc, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.cur, g.ok
}

func (g *GeoService) Err() string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.lastErr
}

// Start resolves the location immediately, then refreshes every 30 minutes
// (every 2 minutes while no location has been resolved yet).
func (g *GeoService) Start() {
	go func() {
		g.refresh()
		for {
			g.mu.RLock()
			ok := g.ok
			g.mu.RUnlock()
			wait := 30 * time.Minute
			if !ok {
				wait = 2 * time.Minute
			}
			t := time.NewTimer(wait)
			select {
			case <-t.C:
				g.refresh()
			case <-g.stop:
				t.Stop()
				return
			}
		}
	}()
}

func (g *GeoService) Close() { close(g.stop) }

// ipwhoResp matches the subset of https://ipwho.is/ we use.
type ipwhoResp struct {
	Success   bool    `json:"success"`
	Message   string  `json:"message"`
	City      string  `json:"city"`
	Region    string  `json:"region"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	IP        string  `json:"ip"`
}

// ipinfoResp matches https://ipinfo.io/json (fallback).
type ipinfoResp struct {
	City    string `json:"city"`
	Region  string `json:"region"`
	Country string `json:"country"`
	Loc     string `json:"loc"`
	IP      string `json:"ip"`
}

func (g *GeoService) refresh() {
	loc, err := g.detect()
	if err != nil {
		g.mu.Lock()
		g.ok = false
		g.lastErr = err.Error()
		g.mu.Unlock()
		log.Printf("geo: %v", err)
		return
	}
	g.mu.Lock()
	changed := !g.ok || g.cur.City != loc.City || g.cur.Lat != loc.Lat || g.cur.Lon != loc.Lon
	g.cur = loc
	g.ok = true
	g.lastErr = ""
	g.mu.Unlock()
	if g.debug && changed {
		log.Printf("geo: %s (%s, %s) via public IP %s", loc.City, loc.Lat, loc.Lon, loc.IP)
	}
}

func (g *GeoService) detect() (GeoLoc, error) {
	// Primary: ipwho.is with Chinese names.
	if loc, err := g.detectIPWho(); err == nil {
		return loc, nil
	} else if g.debug {
		log.Printf("geo: ipwho.is failed: %v", err)
	}
	// Fallback: ipinfo.io.
	return g.detectIPInfo()
}

func (g *GeoService) detectIPWho() (GeoLoc, error) {
	resp, err := g.client.Get("https://ipwho.is/?lang=zh-CN")
	if err != nil {
		return GeoLoc{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return GeoLoc{}, fmt.Errorf("ipwho.is http %d", resp.StatusCode)
	}
	var r ipwhoResp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return GeoLoc{}, err
	}
	if !r.Success || (r.Latitude == 0 && r.Longitude == 0) {
		if r.Message != "" {
			return GeoLoc{}, fmt.Errorf("ipwho.is: %s", r.Message)
		}
		return GeoLoc{}, fmt.Errorf("ipwho.is: no coordinates")
	}
	city := r.City
	if city == "" {
		city = r.Region
	}
	if city == "" {
		city = r.Country
	}
	return GeoLoc{
		Lat:  strconv.FormatFloat(r.Latitude, 'f', 4, 64),
		Lon:  strconv.FormatFloat(r.Longitude, 'f', 4, 64),
		City: city,
		IP:   r.IP,
	}, nil
}

func (g *GeoService) detectIPInfo() (GeoLoc, error) {
	resp, err := g.client.Get("https://ipinfo.io/json")
	if err != nil {
		return GeoLoc{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return GeoLoc{}, fmt.Errorf("ipinfo.io http %d", resp.StatusCode)
	}
	var r ipinfoResp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return GeoLoc{}, err
	}
	lat, lon, ok := splitLoc(r.Loc)
	if !ok {
		return GeoLoc{}, fmt.Errorf("ipinfo.io: bad loc %q", r.Loc)
	}
	city := r.City
	if city == "" {
		city = r.Region
	}
	return GeoLoc{Lat: lat, Lon: lon, City: city, IP: r.IP}, nil
}

// splitLoc splits ipinfo's "lat,lon" field.
func splitLoc(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			lat, lon := s[:i], s[i+1:]
			if lat == "" || lon == "" {
				return "", "", false
			}
			return lat, lon, true
		}
	}
	return "", "", false
}
