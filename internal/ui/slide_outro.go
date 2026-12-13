package ui

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"
)

// The closing slide: a sun rises over the horizon, the year turns to the
// next one, and three keys offer to save a share card. It comes after the
// Slop Index and is not one of the nine recap slides.
type outroSlide struct{}

var outroPalette = Palette{
	BG:     hex("#12062B"),
	FG:     hex("#F3E8FF"),
	Dim:    hex("#8B7BB8"),
	Accent: hex("#29E3F5"),
}

var (
	outroSunTop    = hex("#FFD23F")
	outroSunBottom = hex("#FF2E88")
)

func (outroSlide) Name() string            { return "outro" }
func (outroSlide) Palette(Data) Palette    { return outroPalette }
func (outroSlide) Duration() time.Duration { return 2500 * time.Millisecond }

const (
	sunR       = 12 // radius in pixels; the sun is the top half of a disc
	sunW       = 2*sunR + 1
	sunRows    = sunR / 2
	outroFixed = sunRows + 1 + 1 + digitH + 1 + 2 + 1
	outroGaps  = 3
)

// sunGaps are the pixel rows left empty in the sun, the stripes of a retro
// sunset. They get thicker toward the bottom.
var sunGaps = map[int]bool{6: true, 8: true, 10: true, 11: true}

func (outroSlide) Body(f Frame) string {
	p := outroPalette
	c := newCanvas(f.W, f.H)

	budget := min(outroGaps, max(0, f.H-outroFixed))
	gap := func(i int) int {
		if budget > i {
			return 1
		}
		return 0
	}
	// gap(0) under the horizon, gap(1) before the share keys, gap(2) before
	// the status line.
	y := max(0, (f.H-outroFixed-budget)/2)
	horizon := y + sunRows

	// The sun rises: only its top part shows, and the visible part grows.
	visible := int(ease(clamp01(f.T/0.45))*float64(sunR) + 0.5)
	if visible > 0 {
		blitPixels(c, (f.W-sunW)/2, horizon-(visible+1)/2, sunW, sunR, visible, nil, func(px, py int) color.Color {
			if sunGaps[py] {
				return nil
			}
			dx, dy := float64(px-sunR), float64(sunR)-(float64(py)+0.5)
			if math.Hypot(dx, dy) > sunR+0.5 {
				return nil
			}
			return gradient(sunR, outroSunTop, outroSunBottom)[py]
		})
	}
	// The horizon, a line that fades from pink to cyan.
	lineW := min(f.W-4, 52)
	line := gradient(lineW, outroSunBottom, p.Accent)
	for i := 0; i < lineW; i++ {
		c.set((f.W-lineW)/2+i, horizon, '━', line[i], false)
	}
	y = horizon + 1 + gap(0)

	if f.T >= 0.45 {
		c.centered(y, "S T A Y   T U N E D   F O R   S L O P D O W N", p.Dim, false)
	}
	y++

	// The year rolls over like an odometer, ending on next year's number.
	if f.T >= 0.45 {
		drawNextYear(c, p, f, y)
	}
	y += digitH + gap(1)

	if f.T >= 0.8 {
		drawShareKeys(c, p, f, y)
	}
	y += 2 + gap(2)

	status := f.Data.Status
	switch {
	case status != "":
		c.centered(y, status, p.FG, true)
	case f.T >= 1:
		c.centered(y, "press a key to save a share card · q to quit", p.Dim, false)
	}
	return c.render(p)
}

// drawNextYear shows next year in block digits. The last digit spins through
// a full turn before it settles.
func drawNextYear(c *canvas, p Palette, f Frame, y int) {
	final := itoa(f.Data.Result.Year + 1)
	last := int(final[len(final)-1] - '0')
	spin := clamp01((f.T - 0.45) / 0.35)
	shown := (last + 10 - int(math.Round((1-ease(spin))*11))%10) % 10
	text := final[:len(final)-1] + itoa(shown)
	rows := bigRows(text)
	width := len([]rune(rows[0]))
	colors := gradient(width, outroSunTop, outroSunBottom)
	x0 := (f.W - width) / 2
	for r := range rows {
		for col, ch := range []rune(rows[r]) {
			if ch != ' ' {
				c.set(x0+col, y+r, ch, colors[col], true)
			}
		}
	}
}

// drawShareKeys draws the three share options, each as a key and a name with
// the image size under it. They appear one after the other.
func drawShareKeys(c *canvas, p Palette, f Frame, y int) {
	const gap = 6
	widths := make([]int, len(ShareFormats))
	total := -gap
	for i, sf := range ShareFormats {
		widths[i] = max(len([]rune(sf.label())), len([]rune(sf.size())))
		total += widths[i] + gap
	}
	x := (f.W - total) / 2
	for i, sf := range ShareFormats {
		if f.T >= 0.8+0.06*float64(i) {
			label := []rune(sf.label())
			c.text(x+(widths[i]-len(label))/2, y, "["+sf.Key+"]", p.Accent, true)
			c.text(x+(widths[i]-len(label))/2+4, y, sf.Name, p.FG, true)
			size := sf.size()
			c.text(x+(widths[i]-len([]rune(size)))/2, y+1, size, p.Dim, false)
		}
		x += widths[i] + gap
	}
}

func (s ShareFormat) label() string { return "[" + s.Key + "] " + s.Name }
func (s ShareFormat) size() string  { return fmt.Sprintf("%d×%d", s.W, s.H) }

// ExportStatus words the outcome of a share attempt for the status line.
func ExportStatus(path string, err error) string {
	if err != nil {
		return "Could not save the card: " + shorten(err.Error(), 48)
	}
	return "Saved " + path
}

// ExportSoon is shown while saving a card is not available yet.
const ExportSoon = "Saving a share card is coming in the next update."

func shorten(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}
