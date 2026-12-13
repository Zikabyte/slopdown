package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/zikabyte/slopdown/internal/card"
)

// The closing slide: the Matrix screen from the welcome comes back as a
// sign-off. The rain thins out, a short log confirms the verdict, the tagline
// decodes out of noise, next year rolls over like an odometer and three
// prompt lines offer to save a share card. It comes after the Slop Index and
// is not one of the nine recap slides.
type outroSlide struct{}

func (outroSlide) Name() string            { return "outro" }
func (outroSlide) Palette(Data) Palette    { return welcomePalette }
func (outroSlide) Duration() time.Duration { return 3000 * time.Millisecond }

// Phases of the animation, as shares of it.
const (
	oRainFade   = 0.45 // rain has died out by here
	oLogStart   = 0.06 // first log line starts typing
	oLogStep    = 0.07 // gap between log lines
	oTagStart   = 0.45 // tagline starts decoding
	oTagEnd     = 0.65 // tagline fully decoded
	oYearStart  = 0.55 // next year appears and the last digit starts spinning
	oYearEnd    = 0.85 // the last digit has settled
	oKeysStart  = 0.85 // first share line appears
	oKeysStep   = 0.04 // gap between share lines
	outroFixed  = 3 + 1 + digitH + shareBoxH + 1
	outroGaps   = 4
	shareBoxH   = 3 + 2 // the three lines plus the frame
	outroTagRaw = "STAY TUNED FOR SLOPDOWN"
)

var outroLog = []string{
	"[ OK ] verdict delivered",
	"[ OK ] nothing left your machine",
	"[ OK ] next season loading",
}

// outroTagline is the tagline with a space between letters, like a title
// card.
var outroTagline = spaced(outroTagRaw)

func spaced(s string) string {
	runes := []rune(s)
	out := make([]rune, 0, len(runes)*2)
	for i, r := range runes {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, r)
	}
	return string(out)
}

func (outroSlide) Body(f Frame) string {
	p := welcomePalette
	c := newCanvas(f.W, f.H)
	t := f.T

	budget := min(outroGaps, max(0, f.H-outroFixed))
	gap := func(i int) int {
		if budget > i {
			return 1
		}
		return 0
	}
	// gap(0) between the tagline and the year, which matters most, then
	// under the log, between the year and the box, and before the status
	// line. On a short terminal the later gaps go first.
	y := max(0, (f.H-outroFixed-budget)/2)

	if t < oRainFade {
		density := 0.75
		if t > 0.10 {
			density = 0.75 * (oRainFade - t) / (oRainFade - 0.10)
		}
		c.rain(t, density, welcomeHead, rainTrail)
	}
	drawOutroLog(c, p, t, y)
	y += len(outroLog) + gap(1)

	drawTagline(c, p, t, y)
	y += 1 + gap(0)

	if t >= oYearStart {
		drawNextYear(c, f, y)
	}
	y += digitH + gap(2)

	drawShareLines(c, p, f, y)
	y += shareBoxH + gap(3)

	status := f.Data.Status
	switch {
	case status != "":
		c.centered(y, "> "+status, p.FG, true)
	case t >= 1:
		line := "> press a key to save a share card · q to quit"
		c.centered(y, line, p.Dim, false)
		c.set((f.W+len([]rune(line)))/2+1, y, '█', p.Accent, false)
	}
	return c.render(p)
}

// drawOutroLog types the log lines at the top of the layout. While the rain
// is still falling they sit on a cleared box so they stay readable.
func drawOutroLog(c *canvas, p Palette, t float64, y int) {
	width := 0
	for _, l := range outroLog {
		width = max(width, len([]rune(l)))
	}
	x := (c.w - width) / 2
	if t >= oLogStart && t < oRainFade {
		c.clear(x-2, y-1, width+4, len(outroLog)+2)
	}
	for i, l := range outroLog {
		start := oLogStart + float64(i)*oLogStep
		if t < start {
			break
		}
		runes := []rune(l)
		n := int(clamp01((t-start)/oLogStep) * float64(len(runes)))
		c.text(x, y+i, string(runes[:n]), p.Dim, false)
		// "OK" lights up once it has been typed.
		if n >= 6 {
			c.text(x+2, y+i, "OK", p.Accent, true)
		}
	}
}

// drawTagline decodes the tagline out of noise from left to right.
func drawTagline(c *canvas, p Palette, t float64, y int) {
	if t < oTagStart {
		return
	}
	runes := []rune(outroTagline)
	x0 := (c.w - len(runes)) / 2
	frame := int(t * 40)
	span := (oTagEnd - oTagStart) * 0.8
	for i, r := range runes {
		if r == ' ' {
			continue
		}
		resolved := t >= oTagStart+float64(i)/float64(len(runes))*span+(oTagEnd-oTagStart)*0.2
		if resolved {
			c.set(x0+i, y, r, p.Accent, true)
		} else {
			c.set(x0+i, y, rune(rainGlyphs[hash(i, 0, frame)%uint32(len(rainGlyphs))]), p.Dim, false)
		}
	}
}

// drawNextYear shows next year in block digits. The last digit spins through
// a full turn before it settles.
func drawNextYear(c *canvas, f Frame, y int) {
	final := itoa(f.Data.Result.Year + 1)
	last := int(final[len(final)-1] - '0')
	spin := clamp01((f.T - oYearStart) / (oYearEnd - oYearStart))
	shown := (last + 10 - int(math.Round((1-ease(spin))*11))%10) % 10
	rows := bigRows(final[:len(final)-1] + itoa(shown))
	width := len([]rune(rows[0]))
	colors := gradient(digitH, hex("#B6FFC4"), hex("#00C62E"))
	x0 := (f.W - width) / 2
	for r := range rows {
		for col, ch := range []rune(rows[r]) {
			if ch != ' ' {
				c.set(x0+col, y+r, ch, colors[r], true)
			}
		}
	}
}

// drawShareLines draws the three share options as terminal prompt lines in a
// frame: the key, the platform and the image size, lined up in columns. The
// frame appears first, then the lines one after the other.
func drawShareLines(c *canvas, p Palette, f Frame, y int) {
	if f.T < oKeysStart {
		return
	}
	const title, pad = "Share your year", 2
	nameW, sizeW := 0, 0
	for _, sf := range card.Formats {
		nameW = max(nameW, len([]rune(sf.Name)))
		sizeW = max(sizeW, len([]rune(size(sf))))
	}
	inner := 2 + 3 + 1 + nameW + 2 + sizeW
	boxW := max(inner+2*pad, len([]rune(title))+3) + 2
	bx := (f.W - boxW) / 2

	c.text(bx, y, "╭─ ", p.Dim, false)
	c.text(bx+3, y, title, p.FG, true)
	c.text(bx+3+len([]rune(title)), y, " "+strings.Repeat("─", boxW-len([]rune(title))-5)+"╮", p.Dim, false)
	for r := 1; r <= len(card.Formats); r++ {
		c.set(bx, y+r, '│', p.Dim, false)
		c.set(bx+boxW-1, y+r, '│', p.Dim, false)
	}
	c.text(bx, y+len(card.Formats)+1, "╰"+strings.Repeat("─", boxW-2)+"╯", p.Dim, false)

	x := bx + 1 + (boxW-2-inner)/2
	for i, sf := range card.Formats {
		if f.T < oKeysStart+oKeysStep*float64(i) {
			continue
		}
		row := y + 1 + i
		c.text(x, row, ">", p.Dim, false)
		c.text(x+2, row, "["+sf.Key+"]", p.Accent, true)
		c.text(x+6, row, sf.Name, p.FG, true)
		c.text(x+6+nameW+2, row, size(sf), p.Dim, false)
	}
}

func size(f card.Format) string { return fmt.Sprintf("%d×%d", f.W, f.H) }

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
