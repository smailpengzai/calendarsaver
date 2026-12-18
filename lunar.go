package main

import (
	"container/list"
	"time"

	"github.com/6tail/lunar-go/calendar"
)

// LunarInfo is the lunar-calendar view of one solar date.
type LunarInfo struct {
	Month       string // e.g. "冬"
	Day         string // e.g. "十八"
	MonthDay    string // e.g. "冬月十八"
	Festival    string // lunar festival, e.g. "春节"
	SolarFest   string // solar festival, e.g. "国庆节"
	JieQi       string // solar term falling on this date, e.g. "冬至"
	Animal      string // zodiac animal, e.g. "马"
	YearChinese string
}

// lunarOf converts a solar date to its lunar representation. The lunar-go
// tables are embedded in the library, so this works offline and does not
// depend on the holiday API being reachable.
func lunarOf(t time.Time) LunarInfo {
	s := calendar.NewSolarFromYmd(t.Year(), int(t.Month()), t.Day())
	l := s.GetLunar()
	info := LunarInfo{
		Month:       l.GetMonthInChinese(),
		Day:         l.GetDayInChinese(),
		Festival:    firstFestival(l.GetFestivals()),
		SolarFest:   firstFestival(s.GetFestivals()),
		JieQi:       l.GetJieQi(),
		Animal:      l.GetYearShengXiao(),
		YearChinese: l.GetYearInChinese(),
	}
	info.MonthDay = info.Month + "月" + info.Day
	return info
}

// firstFestival extracts the first entry from a lunar-go festival list.
func firstFestival(l *list.List) string {
	if l == nil || l.Front() == nil {
		return ""
	}
	if s, ok := l.Front().Value.(string); ok {
		return s
	}
	return ""
}

// lunarDayOnly returns the short lunar day label for a grid cell ("初一").
// Festivals are prioritised before the plain day label, and solar terms are
// shown when there is no festival.
func lunarDayOnly(t time.Time) string {
	s := calendar.NewSolarFromYmd(t.Year(), int(t.Month()), t.Day())
	l := s.GetLunar()
	if f := firstFestival(l.GetFestivals()); f != "" {
		return f
	}
	if f := firstFestival(s.GetFestivals()); f != "" {
		return f
	}
	if jq := l.GetJieQi(); jq != "" {
		return jq
	}
	return l.GetDayInChinese()
}
