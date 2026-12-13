package ui

import (
	"fmt"
	"image/color"
	"sort"
	"time"
)

// Slide 2: a contribution graph. One cell per day, a column per week, filled
// in from January to December while the counters add up with it.
type heatmapSlide struct{}

var heatPalette = Palette{
	BG:     hex("#0D1117"),
	FG:     hex("#E6EDF3"),
	Dim:    hex("#7D8590"),
	Accent: hex("#39D353"),
}

// Five levels, from an empty day to the busiest days. The glyph changes with
// the level too, so the graph still reads without colors.
var (
	heatColors = []color.Color{hex("#21262D"), hex("#0E4429"), hex("#006D32"), hex("#26A641"), hex("#39D353")}
	heatGlyphs = []string{"·", "░", "▒", "▓", "█"}
	heatFlash  = hex("#E6EDF3") // the column that is being filled right now
)

func (heatmapSlide) Name() string            { return "heatmap" }
func (heatmapSlide) Palette() Palette        { return heatPalette }
func (heatmapSlide) Duration() time.Duration { return 2200 * time.Millisecond }

const (
	heatLabelW = 4  // room for "Mon "
	heatRows   = 7  // days of the week
	heatTotalH = 16 // rows used by the finished slide
)

func (heatmapSlide) Body(f Frame) string {
	p := heatPalette
	r := f.Data.Result
	c := newCanvas(f.W, f.H)

	days := len(r.DayPrompts)
	jan1 := time.Date(r.Year, time.January, 1, 0, 0, 0, 0, time.UTC)
	offset := int(jan1.Weekday()) // Sunday is row 0, like GitHub
	weeks := (days-1+offset)/heatRows + 1

	// Cells are two columns wide when there is room, so they look square.
	cw := 1
	if f.W >= heatLabelW+weeks*2+2 {
		cw = 2
	}
	gridW := heatLabelW + weeks*cw
	x0 := (f.W - gridW) / 2
	y := max(0, (f.H-heatTotalH)/2)

	c.centered(y, "YOUR ACTIVITY THIS YEAR", p.Accent, true)
	monthY, gridY := y+2, y+3

	level := levelFunc(r.DayPrompts)
	reveal := int(f.T * float64(weeks+1)) // columns drawn so far, plus the flash column
	done := f.T >= 1

	// Month names over the first week of each month.
	lastEnd := -1
	for m := time.January; m <= time.December; m++ {
		first := time.Date(r.Year, m, 1, 0, 0, 0, 0, time.UTC)
		week := (first.YearDay() - 1 + offset) / heatRows
		x := x0 + heatLabelW + week*cw
		if x <= lastEnd {
			continue
		}
		c.text(x, monthY, m.String()[:3], p.Dim, false)
		lastEnd = x + 3
	}
	for i, name := range map[int]string{1: "Mon", 3: "Wed", 5: "Fri"} {
		c.text(x0, gridY+i, name, p.Dim, false)
	}

	shownPrompts, shownDays := 0, 0
	for d := 0; d < days; d++ {
		cell := d + offset
		col, row := cell/heatRows, cell%heatRows
		lv := level(r.DayPrompts[d])
		glyph, fg := heatGlyphs[0], heatColors[0]
		switch {
		case done || col < reveal-1:
			glyph, fg = heatGlyphs[lv], heatColors[lv]
			shownPrompts += r.DayPrompts[d]
			if r.DayPrompts[d] > 0 {
				shownDays++
			}
		case col == reveal-1 && lv > 0:
			glyph, fg = heatGlyphs[lv], heatFlash
		}
		for k := 0; k < cw; k++ {
			c.set(x0+heatLabelW+col*cw+k, gridY+row, []rune(glyph)[0], fg, lv == 4)
		}
	}

	// Legend, right-aligned under the grid.
	legend := "Less "
	lx := x0 + gridW - len(legend) - len(heatGlyphs) - len(" More")
	c.text(lx, gridY+heatRows+1, legend, p.Dim, false)
	for i, g := range heatGlyphs {
		c.set(lx+len(legend)+i, gridY+heatRows+1, []rune(g)[0], heatColors[i], false)
	}
	c.text(lx+len(legend)+len(heatGlyphs), gridY+heatRows+1, " More", p.Dim, false)

	// The counters follow the sweep, so the numbers add up as you watch.
	ty := gridY + heatRows + 3
	c.centered(ty, fmt.Sprintf("%s prompts on %d active days", comma(shownPrompts), shownDays), p.FG, true)
	if done {
		if d, n := busiestDay(r.DayPrompts, jan1); n > 0 {
			c.centered(ty+1, fmt.Sprintf("Busiest day: %s, %s prompts", d.Format("Mon 2 Jan"), comma(n)), p.Dim, false)
		}
		c.centered(ty+2, weekendLine(r.DayPrompts, jan1), p.Accent, false)
	}
	return c.render(p)
}

// levelFunc maps a day's prompt count to a level from 0 to 4. The top level
// starts at the 95th percentile of active days, so one huge day does not
// wash out the rest of the graph.
func levelFunc(day []int) func(int) int {
	var active []int
	for _, n := range day {
		if n > 0 {
			active = append(active, n)
		}
	}
	top := 1
	if len(active) > 0 {
		sort.Ints(active)
		top = max(1, active[(len(active)-1)*95/100])
	}
	return func(n int) int {
		if n <= 0 {
			return 0
		}
		return max(1, min(4, (n*4+top-1)/top))
	}
}

// busiestDay returns the day with the most prompts. Ties go to the earliest.
func busiestDay(day []int, jan1 time.Time) (time.Time, int) {
	best, at := 0, 0
	for i, n := range day {
		if n > best {
			best, at = n, i
		}
	}
	return jan1.AddDate(0, 0, at), best
}

// weekendLine is the one-line joke, picked by how much of the work happened
// on Saturdays and Sundays.
func weekendLine(day []int, jan1 time.Time) string {
	weekend, total := 0, 0
	for i, n := range day {
		total += n
		if wd := jan1.AddDate(0, 0, i).Weekday(); wd == time.Saturday || wd == time.Sunday {
			weekend += n
		}
	}
	share := 0.0
	if total > 0 {
		share = float64(weekend) / float64(total)
	}
	switch {
	case share < 0.15:
		return "Weekends off. The AI gets some rest too."
	case share < 0.30:
		return "Weekends are for side projects. Allegedly."
	}
	return "Weekends are just weekdays with fewer meetings."
}
