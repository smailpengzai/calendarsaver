package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Weather holds the fields we render. Kept small so a failed fetch just means
// the panel shows a dash instead of crashing the saver.
type Weather struct {
	OK       bool
	Temp     float64
	Feels    float64
	Code     int
	Text     string
	Icon     string
	Humidity int
	Wind     float64
	High     float64
	Low      float64
	City     string
	Updated  time.Time
	Sunrise  string
	Sunset   string
	Err      string
}

type WeatherService struct {
	mu       sync.RWMutex
	cur      Weather
	lat, lon string
	city     string
	tz       string
	client   *http.Client
	stop     chan struct{}
}

func NewWeatherService(lat, lon, city string) *WeatherService {
	return &WeatherService{
		lat: lat, lon: lon, city: city,
		client: &http.Client{Timeout: 12 * time.Second},
		stop:   make(chan struct{}),
	}
}

func (w *WeatherService) Get() Weather {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.cur
}

// Start fetches immediately then refreshes every 20 minutes.
func (w *WeatherService) Start() {
	go func() {
		w.refresh()
		t := time.NewTicker(20 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				w.refresh()
			case <-w.stop:
				return
			}
		}
	}()
}

func (w *WeatherService) Close() { close(w.stop) }

// zone returns the IANA name used for sunrise/sunset, so the times match the
// clock on screen instead of a hard-coded region.
func (w *WeatherService) zone() string {
	if w.tz != "" {
		return w.tz
	}
	if localZoneName != "" {
		return localZoneName
	}
	return "UTC"
}

type omResp struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		Apparent    float64 `json:"apparent_temperature"`
		Humidity    int     `json:"relative_humidity_2m"`
		Code        int     `json:"weather_code"`
		Wind        float64 `json:"wind_speed_10m"`
	} `json:"current"`
	Daily struct {
		Max     []float64 `json:"temperature_2m_max"`
		Min     []float64 `json:"temperature_2m_min"`
		Sunrise []string  `json:"sunrise"`
		Sunset  []string  `json:"sunset"`
	} `json:"daily"`
}

func (w *WeatherService) refresh() {
	q := url.Values{}
	q.Set("latitude", w.lat)
	q.Set("longitude", w.lon)
	q.Set("current", "temperature_2m,apparent_temperature,relative_humidity_2m,weather_code,wind_speed_10m")
	q.Set("daily", "temperature_2m_max,temperature_2m_min,sunrise,sunset")
	q.Set("timezone", w.zone())
	q.Set("forecast_days", "1")

	endpoint := "https://api.open-meteo.com/v1/forecast?" + q.Encode()
	resp, err := w.client.Get(endpoint)
	if err != nil {
		w.setErr(err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		w.setErr(fmt.Errorf("http %d", resp.StatusCode))
		return
	}
	var r omResp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		w.setErr(err)
		return
	}

	text, icon := weatherText(r.Current.Code)
	out := Weather{
		OK: true, Temp: r.Current.Temperature, Feels: r.Current.Apparent,
		Code: r.Current.Code, Text: text, Icon: icon,
		Humidity: r.Current.Humidity, Wind: r.Current.Wind,
		City: w.city, Updated: time.Now(),
	}
	if len(r.Daily.Max) > 0 {
		out.High, out.Low = r.Daily.Max[0], r.Daily.Min[0]
	}
	if len(r.Daily.Sunrise) > 0 && len(r.Daily.Sunrise[0]) >= 16 {
		out.Sunrise = r.Daily.Sunrise[0][11:16]
	}
	if len(r.Daily.Sunset) > 0 && len(r.Daily.Sunset[0]) >= 16 {
		out.Sunset = r.Daily.Sunset[0][11:16]
	}

	w.mu.Lock()
	w.cur = out
	w.mu.Unlock()
}

func (w *WeatherService) setErr(err error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	// Keep the last good reading on screen but note the failure.
	w.cur.Err = err.Error()
	w.cur.City = w.city
}

// weatherText maps WMO codes to Chinese descriptions and a glyph key.
func weatherText(code int) (string, string) {
	switch code {
	case 0:
		return "晴", "sun"
	case 1:
		return "晴间多云", "suncloud"
	case 2:
		return "多云", "suncloud"
	case 3:
		return "阴", "cloud"
	case 45, 48:
		return "雾", "fog"
	case 51, 53, 55:
		return "毛毛雨", "rain"
	case 56, 57:
		return "冻雨", "rain"
	case 61:
		return "小雨", "rain"
	case 63:
		return "中雨", "rain"
	case 65:
		return "大雨", "rain"
	case 66, 67:
		return "冻雨", "rain"
	case 71, 73, 75:
		return "雪", "snow"
	case 77:
		return "米雪", "snow"
	case 80, 81:
		return "阵雨", "rain"
	case 82:
		return "强阵雨", "rain"
	case 85, 86:
		return "阵雪", "snow"
	case 95:
		return "雷阵雨", "storm"
	case 96, 99:
		return "雷雨冰雹", "storm"
	}
	return "未知", "cloud"
}
