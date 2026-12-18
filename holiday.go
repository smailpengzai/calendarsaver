package main

import (
	"log"
	"sync"
	"time"

	"github.com/smailpengzai/timor-holiday-sdk-go/holiday"
)

// HolidayDay is one entry from the timor holiday API: whether the date is a
// day off, the festival name, and (for make-up workdays) the reason.
type HolidayDay struct {
	Holiday bool
	Name    string
	Wage    int
	Target  string
	Rest    int
}

// HolidayService caches one year of holiday data and refreshes it daily.
// The timor API is a community service with a strict per-IP quota, so the
// calendar never queries per frame and only refetches when the year rolls
// over or a day has passed.
type HolidayService struct {
	mu      sync.RWMutex
	year    int
	days    map[string]HolidayDay // key: "2006-01-02" (full date)
	ok      bool
	lastErr string
	updated time.Time
	client  *holiday.Client
	stop    chan struct{}
	debug   bool
}

func NewHolidayService(debug bool) *HolidayService {
	return &HolidayService{
		client: holiday.NewClient(),
		stop:   make(chan struct{}),
		debug:  debug,
	}
}

func (h *HolidayService) Start() {
	go func() {
		h.refresh()
		t := time.NewTicker(12 * time.Hour)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				h.refresh()
			case <-h.stop:
				return
			}
		}
	}()
}

func (h *HolidayService) Close() { close(h.stop) }

// Get returns the holiday entry for a date, or false when the date is not a
// special day (a plain workday/weekend).
func (h *HolidayService) Get(t time.Time) (HolidayDay, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	d, ok := h.days[t.Format("2006-01-02")]
	return d, ok
}

// IsHoliday reports whether the date is a statutory day off.
func (h *HolidayService) IsHoliday(t time.Time) bool {
	d, ok := h.Get(t)
	return ok && d.Holiday
}

// Name returns the festival name for the date, if any.
func (h *HolidayService) Name(t time.Time) string {
	d, ok := h.Get(t)
	if !ok {
		return ""
	}
	return d.Name
}

// refresh fetches the whole year (and the next one, since the API keeps data
// one year ahead) and swaps the cache atomically.
func (h *HolidayService) refresh() {
	now := time.Now()
	year := now.Year()
	days := map[string]HolidayDay{}
	for y := year; y <= year+1; y++ {
		resp, err := h.client.GetYear(time.Date(y, 1, 1, 0, 0, 0, 0, time.Local).Format("2006")+"/", false, false)
		if err != nil {
			h.mu.Lock()
			h.lastErr = err.Error()
			h.mu.Unlock()
			log.Printf("holiday: fetch %d: %v", y, err)
			continue
		}
		for _, info := range resp.Holiday {
			if info == nil || info.Date == "" {
				continue
			}
			days[info.Date] = HolidayDay{
				Holiday: info.Holiday, Name: info.Name, Wage: info.Wage,
				Target: info.Target, Rest: info.Rest,
			}
		}
	}
	if len(days) == 0 {
		return
	}
	h.mu.Lock()
	h.year = year
	h.days = days
	h.ok = true
	h.lastErr = ""
	h.updated = time.Now()
	h.mu.Unlock()
	if h.debug {
		log.Printf("holiday: loaded %d entries for %d (official days off + make-up workdays)", len(days), year)
	}
}

