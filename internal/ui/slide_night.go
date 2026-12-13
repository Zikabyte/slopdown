package ui

import (
	"fmt"
	"image/color"
	"math"
	"time"
)

// Slide 7: a night sky. Stars twinkle, a moon rises, and a 24-hour strip
// shows when you prompt, with the hours after midnight in lavender and the
// busiest hour in moonlight yellow.
type nightSlide struct{}

var nightPalette = Palette{
	BG:     hex("#0A0720"),
	FG:     hex("#E4E0FF"),
	Dim:    hex("#6A6699"),
	Accent: hex("#B8A8FF"),
}

var (
	nightMoon    = hex("#F4EFD0")
	nightGlow    = hex("#FFE9A8")
	nightDayBar  = hex("#4B5596")
	nightStarCol = hex("#C9C6F2")
)

func (nightSlide) Name() string            { return "night" }
func (nightSlide) Palette(Data) Palette    { return nightPalette }
func (nightSlide) Duration() time.Duration { return 2400 * time.Millisecond }

const (
	nightSkyRows = 7
	nightBarRows = 4
	nightTotalH  = 18
	nightBlockW  = 30
	moonPx       = 12
)

type rect struct{ x, y, w, h int }

func (r rect) has(x, y int) bool { return x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h }

func (nightSlide) Body(f Frame) string {
	p := nightPalette
	r := f.Data.Result
	c := newCanvas(f.W, f.H)

	y0 := max(0, (f.H-nightTotalH)/2)
	c.centered(y0, "LATE-NIGHT CODING SESSIONS", p.Accent, true)

	skyTop := y0 + 2
	width := nightBlockW + 6 + moonPx
	ax := (f.W - width) / 2
	mx := ax + nightBlockW + 6
	text := rect{ax, skyTop, nightBlockW, nightSkyRows}
	moon := rect{mx, skyTop, moonPx, moonPx / 2}

	drawStars(c, f.T, skyTop, []rect{text, moon})

	// The moon rises from the bottom of the sky.
	rise := int((1 - ease(clamp01(f.T/0.4))) * float64(moonPx/2))
	blitPixels(c, mx, skyTop+rise, moonPx, moonPx, (nightSkyRows-rise)*2, nil, func(px, py int) color.Color {
		x, y := float64(px)+0.5, float64(py)+0.5
		inMoon := math.Hypot(x-6, y-6) <= 5.6
		bite := math.Hypot(x-8.4, y-4.2) <= 4.6
		if inMoon && !bite {
			return nightMoon
		}
		return nil
	})

	// The count of sessions after midnight, counting up.
	final := len(itoa(r.LateNightSessions))
	shown := int(float64(r.LateNightSessions)*ease(clamp01((f.T-0.2)/0.4)) + 0.5)
	rows := digitRows(shown, final)
	dw := len([]rune(rows[0]))
	colors := gradient(max(dw, 2), nightMoon, p.Accent)
	for i := range rows {
		for col, ch := range []rune(rows[i]) {
			if ch != ' ' {
				c.set(ax+(nightBlockW-dw)/2+col, skyTop+i, ch, colors[col], true)
			}
		}
	}
	if f.T >= 0.5 {
		c.centered2(ax, nightBlockW, skyTop+5, "sessions after midnight", p.FG, true)
		share := 0
		if r.Sessions > 0 {
			share = int(float64(r.LateNightSessions)/float64(r.Sessions)*100 + 0.5)
		}
		c.centered2(ax, nightBlockW, skyTop+6, fmt.Sprintf("00:00–04:59 · %d%% of sessions", share), p.Dim, false)
	}

	drawHourStrip(c, p, f, skyTop+nightSkyRows+1)

	if f.T >= 1 {
		c.centered(y0+nightTotalH-1, nightJoke(r.LateNightSessions, r.Sessions), p.Dim, false)
	}
	return c.render(p)
}

// centered2 centers s inside the column [x, x+w) of row y.
func (c *canvas) centered2(x, w, y int, s string, fg color.Color, bold bool) {
	c.text(x+(w-len([]rune(s)))/2, y, s, fg, bold)
}

// drawStars scatters twinkling stars over the sky, skipping the areas where
// text and the moon go. Stars switch on gradually as the slide appears.
func drawStars(c *canvas, t float64, top int, skip []rect) {
	frame := int(t * 10)
	for y := top; y < top+nightSkyRows; y++ {
		for x := 0; x < c.w; x++ {
			if hash(x, y, 0)%29 != 0 {
				continue
			}
			covered := false
			for _, s := range skip {
				if s.has(x, y) {
					covered = true
				}
			}
			if covered || float64(hash(x, y, 1)%100)/100 > clamp01(t*1.6) {
				continue
			}
			glyph := []rune{'·', '.', '*', '+'}[hash(x, y, 2)%4]
			if (frame+int(hash(x, y, 3)%4))%4 == 0 { // blink
				glyph = '·'
			}
			c.set(x, y, glyph, nightStarCol, false)
		}
	}
}

// drawHourStrip draws one bar per hour of the day, two cells wide, growing
// from the left. The caret above the busiest hour shows its time.
func drawHourStrip(c *canvas, p Palette, f Frame, y int) {
	r := f.Data.Result
	const hourW = 2
	x0 := (f.W - 24*hourW) / 2
	peak := 0
	for _, n := range r.HourPrompts {
		peak = max(peak, n)
	}
	glyphs := []rune("▁▂▃▄▅▆▇█")

	for h := 0; h < 24; h++ {
		grow := ease(clamp01((f.T - 0.4 - float64(h)*0.02) / 0.3))
		units := 0
		if peak > 0 {
			units = int(float64(r.HourPrompts[h])/float64(peak)*float64(nightBarRows*8)*grow + 0.5)
		}
		col := nightDayBar
		switch {
		case h == r.BusiestHour && f.T >= 0.9:
			col = nightGlow
		case h < 5:
			col = p.Accent
		}
		for row := 0; row < nightBarRows; row++ {
			u := min(8, max(0, units-(nightBarRows-1-row)*8))
			if u == 0 {
				continue
			}
			for k := 0; k < hourW; k++ {
				c.set(x0+h*hourW+k, y+1+row, glyphs[u-1], col, false)
			}
		}
		if h%3 == 0 {
			c.text(x0+h*hourW, y+1+nightBarRows, fmt.Sprintf("%02d", h), p.Dim, false)
		}
	}
	if r.BusiestHour >= 0 && f.T >= 0.9 {
		label := fmt.Sprintf("%02d:00 ▼", r.BusiestHour)
		lx := min(max(0, x0+r.BusiestHour*hourW-(len([]rune(label))-1)), f.W-len([]rune(label)))
		c.text(lx, y, label, nightGlow, true)
	}
}

// nightJoke is the one-line commentary, picked by how many sessions started
// after midnight.
func nightJoke(late, sessions int) string {
	share := 0.0
	if sessions > 0 {
		share = float64(late) / float64(sessions)
	}
	switch {
	case late == 0:
		return "A healthy sleep schedule. Suspicious."
	case share < 0.10:
		return "Mostly daylight. Mostly."
	case share < 0.25:
		return "The moon knows your commit history."
	}
	return "Sleep is a suggestion."
}
