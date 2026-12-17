package main

import (
	"fmt"
	"image/color"
	"time"
)

// lunarInfo returns a short Chinese label for a solar date (festival, solar
// term or lunar day) using a small embedded table so the saver has zero
// external data dependencies.
func lunarLabel(t time.Time) string {
	// Solar festivals (month/day).
	md := int(t.Month())*100 + t.Day()
	fest := map[time.Month]map[int]string{
		1:  {1: "元旦"},
		3:  {8: "妇女节", 12: "植树节"},
		4:  {1: "愚人节", 5: "清明"},
		5:  {1: "劳动节", 4: "青年节"},
		6:  {1: "儿童节"},
		7:  {1: "建党节"},
		8:  {1: "建军节"},
		9:  {10: "教师节"},
		10: {1: "国庆节"},
	}
	if m, ok := fest[time.Month(t.Month())]; ok {
		if s, ok := m[t.Day()]; ok {
			return s
		}
	}
	_ = md
	return ""
}

// Lunar conversions for the few fixed-date festivals we care about.
func lunarFestival(t time.Time) string {
	y := t.Year()
	// Lunar new year dates (solar) for 2025-2030.
	cny := map[int][2]int{
		2025: {1, 29}, 2026: {2, 17}, 2027: {2, 6}, 2028: {1, 26}, 2029: {2, 13}, 2030: {2, 3},
	}
	if d, ok := cny[y]; ok && int(t.Month()) == d[0] && t.Day() == d[1] {
		return "春节"
	}
	mid := map[int][2]int{
		2025: {10, 6}, 2026: {9, 25}, 2027: {9, 15}, 2028: {10, 3}, 2029: {9, 22}, 2030: {9, 12},
	}
	if d, ok := mid[y]; ok && int(t.Month()) == d[0] && t.Day() == d[1] {
		return "中秋"
	}
	duan := map[int][2]int{
		2025: {5, 31}, 2026: {6, 19}, 2027: {6, 9}, 2028: {5, 28}, 2029: {6, 16}, 2030: {6, 5},
	}
	if d, ok := duan[y]; ok && int(t.Month()) == d[0] && t.Day() == d[1] {
		return "端午"
	}
	return ""
}

// solarTerm returns the Chinese name of a solar term for a date (approximate
// day-of-month pairs; good enough for a decorative saver).
func solarTerm(t time.Time) string {
	type st struct {
		m, d int
		name string
	}
	terms := []st{
		{1, 5, "小寒"}, {1, 20, "大寒"}, {2, 4, "立春"}, {2, 19, "雨水"},
		{3, 5, "惊蛰"}, {3, 20, "春分"}, {4, 5, "清明"}, {4, 20, "谷雨"},
		{5, 5, "立夏"}, {5, 21, "小满"}, {6, 6, "芒种"}, {6, 21, "夏至"},
		{7, 7, "小暑"}, {7, 23, "大暑"}, {8, 7, "立秋"}, {8, 23, "处暑"},
		{9, 8, "白露"}, {9, 23, "秋分"}, {10, 8, "寒露"}, {10, 23, "霜降"},
		{11, 7, "立冬"}, {11, 22, "小雪"}, {12, 7, "大雪"}, {12, 22, "冬至"},
	}
	m, d := int(t.Month()), t.Day()
	for _, x := range terms {
		if m == x.m && abs(d-x.d) <= 1 {
			return x.name
		}
	}
	return ""
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func weekdayCN(w time.Weekday) string {
	switch w {
	case time.Sunday:
		return "星期日"
	case time.Monday:
		return "星期一"
	case time.Tuesday:
		return "星期二"
	case time.Wednesday:
		return "星期三"
	case time.Thursday:
		return "星期四"
	case time.Friday:
		return "星期五"
	default:
		return "星期六"
	}
}

func weekdayShort(w time.Weekday) string {
	return [...]string{"日", "一", "二", "三", "四", "五", "六"}[w]
}

// drawCalendar renders the large month grid card.
func drawCalendar(c *Canvas, x, y, w, h float64, now time.Time, p Palette, f *Fonts) {
	c.FillRoundRect(x, y, x+w, y+h, S(22), p.Panel)
	c.StrokeRoundRect(x, y, x+w, y+h, S(22), S(1.2), p.Edge)

	year, month := now.Year(), now.Month()
	title := fmt.Sprintf("%d年%d月", year, month)
	c.Text(x+S(28), y+S(52), title, f.Bold28, p.Ink)

	// month navigation hint
	c.TextRight(x+w-S(28), y+S(50), fmt.Sprintf("共%d天 · %s", time.Date(year, month+1, 0, 0, 0, 0, 0, now.Location()).Day(), weekdayCN(now.Weekday())), f.Reg14, p.Sub)

	// weekday header
	gridX := x + S(24)
	gridY := y + S(86)
	cellW := (w - S(48)) / 7
	var headY = gridY + S(18)
	heads := []string{"日", "一", "二", "三", "四", "五", "六"}
	for i, s := range heads {
		col := p.Sub
		if i == 0 || i == 6 {
			col = p.Accent
		}
		c.TextCenter(gridX+cellW*(float64(i)+0.5), headY, s, f.Reg16, col)
	}

	// first day offset (Sunday-based)
	first := time.Date(year, month, 1, 0, 0, 0, 0, now.Location())
	offset := int(first.Weekday())
	daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, now.Location()).Day()
	prevDays := time.Date(year, month, 0, 0, 0, 0, 0, now.Location()).Day()

	today := now.Day()
	cellH := (h - S(150)) / 6
	if cellH < S(40) {
		cellH = S(40)
	}
	for row := 0; row < 6; row++ {
		for col := 0; col < 7; col++ {
			idx := row*7 + col
			d := idx - offset + 1
			cy := gridY + S(40) + float64(row)*cellH + cellH/2
			cx := gridX + float64(col)*cellW + cellW/2

			// month boundary blanks: keep it clean, show faded adjacent days
			var label string
			faded := false
			if d < 1 {
				label = fmt.Sprintf("%d", prevDays+d)
				faded = true
				d = 0
			} else if d > daysInMonth {
				label = fmt.Sprintf("%d", d-daysInMonth)
				faded = true
			} else {
				label = fmt.Sprintf("%d", d)
			}

			isToday := !faded && d == today
			txtCol := p.Ink
			if faded {
				txtCol = color.RGBA{p.Ink.R, p.Ink.G, p.Ink.B, 70}
			}
			if col == 0 || col == 6 {
				if !faded && !isToday {
					txtCol = p.Accent
				}
			}
			if isToday {
				c.FillCircle(cx, cy-S(2), S(19), color.RGBA{p.Accent.R, p.Accent.G, p.Accent.B, 235})
				txtCol = color.RGBA{18, 22, 34, 255}
			}
			face := f.Reg18
			if isToday {
				face = f.Bold18
			}
			c.TextCenter(cx, cy+S(4), label, face, txtCol)

			// weekend / festival marker could go here
		}
	}
}

// drawClock renders the hero clock + date block.
func drawClock(c *Canvas, x, y float64, now time.Time, p Palette, f *Fonts) {
	hm := now.Format("15:04")
	sec := fmt.Sprintf("%02d", now.Second())
	c.Text(x, y+S(96), hm, f.Bold110, p.Ink)
	hmW := float64(c.Measure(hm, f.Bold110))
	c.Text(x+hmW+S(14), y+S(96), sec, f.Bold38, color.RGBA{p.Accent.R, p.Accent.G, p.Accent.B, 220})

	dateLine := fmt.Sprintf("%d年%d月%d日", now.Year(), now.Month(), now.Day())
	c.Text(x+S(4), y+S(148), dateLine+"  "+weekdayCN(now.Weekday()), f.Reg22, p.Sub)

	// lunar/festival/solar-term tag line
	var tags []string
	if fes := lunarFestival(now); fes != "" {
		tags = append(tags, fes)
	}
	if sf := lunarLabel(now); sf != "" {
		tags = append(tags, sf)
	}
	if st := solarTerm(now); st != "" {
		tags = append(tags, st)
	}
	tags = append(tags, fmt.Sprintf("第%d周", isoWeek(now)))
	if len(tags) > 0 {
		line := ""
		for i, t := range tags {
			if i > 0 {
				line += " · "
			}
			line += t
		}
		c.Text(x+S(4), y+S(184), line, f.Reg16, p.Accent)
	}
}

func isoWeek(t time.Time) int {
	_, w := t.ISOWeek()
	return w
}

// drawWeather renders the weather card on the right.
func drawWeather(c *Canvas, x, y, w, h float64, wth Weather, p Palette, f *Fonts) {
	c.FillRoundRect(x, y, x+w, y+h, S(22), p.Panel)
	c.StrokeRoundRect(x, y, x+w, y+h, S(22), S(1.2), p.Edge)

	if !wth.OK {
		c.Text(x+S(28), y+S(52), wth.City, f.Bold22, p.Ink)
		c.Text(x+S(28), y+S(100), "天气暂不可用", f.Reg18, p.Sub)
		if wth.Err != "" {
			c.Text(x+S(28), y+S(126), "稍后自动重试", f.Reg14, p.Sub)
		}
		return
	}

	c.Text(x+S(28), y+S(50), wth.City+" 天气", f.Bold22, p.Ink)
	drawWeatherIcon(c, x+w-S(72), y+S(74), wth.Icon, p)

	tempStr := fmt.Sprintf("%.0f°", wth.Temp)
	c.Text(x+S(30), y+S(128), tempStr, f.Bold72, p.Ink)
	c.Text(x+S(28), y+S(160), wth.Text+" · 体感 "+fmt.Sprintf("%.0f°", wth.Feels), f.Reg16, p.Sub)

	c.Text(x+S(28), y+S(196), fmt.Sprintf("湿度 %d%%   风速 %.0f km/h", wth.Humidity, wth.Wind), f.Reg14, p.Sub)
	if wth.High > -900 {
		c.Text(x+S(28), y+S(222), fmt.Sprintf("最高 %.0f°   最低 %.0f°", wth.High, wth.Low), f.Reg14, p.Sub)
	}
	if wth.Sunrise != "" && wth.Sunset != "" {
		c.Text(x+S(28), y+S(248), fmt.Sprintf("日出 %s   日落 %s", wth.Sunrise, wth.Sunset), f.Reg14, p.Sub)
	}
}

// drawWeatherIcon draws a simple vector glyph for the weather condition.
func drawWeatherIcon(c *Canvas, cx, cy float64, icon string, p Palette) {
	sun := color.RGBA{255, 214, 102, 255}
	cloud := color.RGBA{240, 246, 255, 235}
	blue := color.RGBA{140, 196, 255, 255}
	s := uiScale
	pt := func(dx, dy float64) (float64, float64) { return cx + dx*s, cy + dy*s }

	switch icon {
	case "sun":
		c.FillCircle(cx, cy, S(17), sun)
		for i := 0; i < 8; i++ {
			ang := float64(i) * 3.14159 / 4
			c.Line(cx+cos(ang)*S(22), cy+sin(ang)*S(22), cx+cos(ang)*S(30), cy+sin(ang)*S(30), S(3.5), sun)
		}
	case "suncloud":
		x, y := pt(12, -12)
		c.FillCircle(x, y, S(12), sun)
		x, y = pt(-10, 6)
		c.FillCircle(x, y, S(14), cloud)
		x, y = pt(6, 4)
		c.FillCircle(x, y, S(17), cloud)
		x, y = pt(-26, 12)
		c.FillCircle(x, y, S(10), cloud)
		x1, y1 := pt(-34, 12)
		x2, y2 := pt(26, 26)
		c.FillRoundRect(x1, y1, x2, y2, S(8), cloud)
	case "cloud":
		x, y := pt(-14, 4)
		c.FillCircle(x, y, S(14), cloud)
		x, y = pt(4, -2)
		c.FillCircle(x, y, S(18), cloud)
		x, y = pt(20, 6)
		c.FillCircle(x, y, S(13), cloud)
		x1, y1 := pt(-28, 8)
		x2, y2 := pt(32, 24)
		c.FillRoundRect(x1, y1, x2, y2, S(10), cloud)
	case "rain":
		x, y := pt(-12, -6)
		c.FillCircle(x, y, S(13), cloud)
		x, y = pt(4, -12)
		c.FillCircle(x, y, S(17), cloud)
		x, y = pt(18, -4)
		c.FillCircle(x, y, S(12), cloud)
		x1, y1 := pt(-26, -2)
		x2, y2 := pt(30, 12)
		c.FillRoundRect(x1, y1, x2, y2, S(9), cloud)
		for i := -2; i <= 2; i++ {
			c.Line(cx+float64(i)*13*s-8*s, cy+18*s, cx+float64(i)*13*s-12*s, cy+30*s, S(3.2), blue)
		}
	case "snow":
		x, y := pt(-12, -8)
		c.FillCircle(x, y, S(13), cloud)
		x, y = pt(4, -14)
		c.FillCircle(x, y, S(17), cloud)
		x, y = pt(18, -6)
		c.FillCircle(x, y, S(12), cloud)
		x1, y1 := pt(-26, -4)
		x2, y2 := pt(30, 10)
		c.FillRoundRect(x1, y1, x2, y2, S(9), cloud)
		for i := 0; i < 5; i++ {
			x, y = pt(-24+float64(i)*12, 22+float64(i%2)*8)
			c.FillCircle(x, y, S(3), cloud)
		}
	case "fog":
		for i := 0; i < 4; i++ {
			c.Line(cx-26*s, cy-12*s+float64(i)*12*s, cx+26*s, cy-12*s+float64(i)*12*s, S(4), cloud)
		}
	case "storm":
		x, y := pt(-12, -8)
		c.FillCircle(x, y, S(13), cloud)
		x, y = pt(4, -14)
		c.FillCircle(x, y, S(17), cloud)
		x, y = pt(18, -6)
		c.FillCircle(x, y, S(12), cloud)
		x1, y1 := pt(-26, -4)
		x2, y2 := pt(30, 10)
		c.FillRoundRect(x1, y1, x2, y2, S(9), cloud)
		x1, y1 = pt(0, 12)
		x2, y2 = pt(-10, 26)
		c.Line(x1, y1, x2, y2, S(4), sun)
		x1, y1 = pt(-10, 26)
		x2, y2 = pt(2, 26)
		c.Line(x1, y1, x2, y2, S(4), sun)
		x1, y1 = pt(2, 26)
		x2, y2 = pt(-8, 38)
		c.Line(x1, y1, x2, y2, S(4), sun)
	default:
		c.FillCircle(cx, cy, S(18), cloud)
	}
}

func cos(x float64) float64 {
	// tiny cos/sin using Taylor around 0 reduced by pi/2 — avoids importing
	// math just for a handful of icon lines.
	if x > 3.14159 {
		x -= 6.28318
	}
	if x < -3.14159 {
		x += 6.28318
	}
	// map to [-pi/2, pi/2]
	if x > 1.5708 {
		x = 3.14159 - x
	}
	if x < -1.5708 {
		x = -3.14159 - x
	}
	x2 := x * x
	return 1 - x2/2 + x2*x2/24 - x2*x2*x2/720
}

func sin(x float64) float64 {
	return cos(x - 1.5707963)
}
