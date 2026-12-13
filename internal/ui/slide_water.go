package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/zikabyte/slopdown/internal/water"
)

// Slide 5: a glass fills with water while the number counts up. One full
// glass is 250 mL, so a small total fills it only partway and a big one fills
// it to the brim. Deep sea blues.
type waterSlide struct{}

var waterPalette = Palette{
	BG:     hex("#04121F"),
	FG:     hex("#E3F4FF"),
	Dim:    hex("#5F8CA8"),
	Accent: hex("#3DB8FF"),
}

var (
	waterSurface = hex("#8FE0FF")
	waterDeep    = hex("#0B5FA8")
	waterBubble  = hex("#CFF1FF")
)

func (waterSlide) Name() string            { return "water" }
func (waterSlide) Palette(Data) Palette    { return waterPalette }
func (waterSlide) Duration() time.Duration { return 2400 * time.Millisecond }

const (
	glassFullML = 250 // one glass, the first unit in internal/water
	glassRows   = 6   // interior rows of the glass
	glassTopW   = 25  // interior width at the rim; each row down is 2 narrower
	waterTotalH = 19
)

func (waterSlide) Body(f Frame) string {
	p := waterPalette
	c := newCanvas(f.W, f.H)
	ml := f.Data.WaterML
	prog := ease(f.T)

	y0 := max(0, (f.H-waterTotalH)/2)
	cx := f.W / 2
	c.centered(y0, "ESTIMATED WATER WASTED THIS YEAR", p.Accent, true)

	glassTop := y0 + 2
	level := math.Min(1, ml/glassFullML) * prog
	drawGlass(c, p, cx, glassTop, level, f.T)

	// The number: "~127 mL", counting up with the water.
	text := strings.TrimPrefix(water.Format(ml), "~")
	num, unit, _ := strings.Cut(text, " ")
	decimals := 0
	if i := strings.IndexByte(num, '.'); i >= 0 {
		decimals = len(num) - i - 1
	}
	shown := fmt.Sprintf("%*.*f", len(num), decimals, ml*prog/unitDivisor(unit))
	rows := bigRows(shown)
	width := len([]rune(rows[0]))
	colors := gradient(width, hex("#9BE3FF"), hex("#1E90E8"))

	ny := glassTop + glassRows + 2
	total := 2 + width + 1 + len(unit) // "~ " + digits + " mL"
	nx := (f.W - total) / 2
	for r := range rows {
		for col, ch := range []rune(rows[r]) {
			if ch != ' ' {
				c.set(nx+2+col, ny+r, ch, colors[col], true)
			}
		}
	}
	c.set(nx, ny+digitH/2, '~', p.Dim, false)
	c.text(nx+2+width+1, ny+digitH-1, unit, p.Dim, false)

	if f.T >= 1 {
		c.centered(ny+digitH+1, water.Comparison(ml), p.FG, true)
		c.centered(ny+digitH+2, waterJoke(ml), p.Dim, false)
		note := fmt.Sprintf("%.2g mL × %s prompts · rough estimate, not science", f.Data.MLPerPrompt, comma(f.Data.Result.Prompts))
		c.centered(ny+digitH+3, note, p.Dim, false)
	}
	return c.render(p)
}

// unitDivisor converts millilitres to the unit that is shown.
func unitDivisor(unit string) float64 {
	if unit == "L" {
		return 1000
	}
	return 1
}

// drawGlass draws a tapered glass with water up to level (0 to 1), a
// pouring stream while it fills, and a few bubbles rising in the water.
func drawGlass(c *canvas, p Palette, cx, top int, level, t float64) {
	units := int(level*float64(glassRows*8) + 0.5)
	body := gradient(glassRows, p.Accent, waterDeep)
	frame := int(t * 14)
	glyphs := []rune("▁▂▃▄▅▆▇█")

	// Water height per column: the level plus a small wave that moves while
	// the glass fills and settles when it is done.
	wave := func(x int) int {
		if units == 0 || units >= glassRows*8 {
			return units
		}
		amp := 1.6 * (1 - clamp01((t-0.8)/0.2))
		return units + int(math.Round(amp*math.Sin(float64(x)*0.55+t*18)))
	}

	surfaceRow := glassRows // the first row from the top that has water in the middle
	for r := 0; r < glassRows; r++ {
		iw := glassTopW - 2*r
		left := cx - iw/2
		for x := left; x < left+iw; x++ {
			u := min(glassRows*8, max(0, wave(x))) - (glassRows-1-r)*8
			if u <= 0 {
				continue
			}
			if x == cx && r < surfaceRow {
				surfaceRow = r
			}
			if u >= 8 {
				c.set(x, top+r, '█', body[r], false)
			} else {
				c.set(x, top+r, glyphs[u-1], waterSurface, false)
			}
		}
		c.set(left-1, top+r, '╲', p.Dim, false)
		c.set(left+iw, top+r, '╱', p.Dim, false)
	}
	baseW := glassTopW - 2*(glassRows-1)
	c.text(cx-baseW/2-1, top+glassRows, "╰"+repeat("─", baseW)+"╯", p.Dim, false)

	// Bubbles show only inside solid water, so they never float in air.
	for k := 0; k < 6; k++ {
		r := glassRows - 1 - (int(hash(k, 2, 0)%uint32(glassRows))+frame)%glassRows
		iw := glassTopW - 2*r
		x := cx - iw/2 + 1 + int(hash(k, 1, 0)%uint32(iw-2))
		if (glassRows-1-r)*8+8 <= wave(x) {
			c.set(x, top+r, '°', waterBubble, false)
		}
	}

	// The stream from above, until the glass is nearly done.
	if units > 0 && t < 0.9 {
		g := '│'
		if frame%2 == 1 {
			g = '╎'
		}
		for y := top - 1; y < top+surfaceRow; y++ {
			c.set(cx, y, g, waterSurface, false)
		}
	}
}

// waterJoke is the one-line commentary, picked by the size of the total.
func waterJoke(ml float64) string {
	switch {
	case ml < glassFullML:
		return "Less than a glass. Hardly a flood."
	case ml < 5_000:
		return "A few bottles. Nobody is panicking yet."
	case ml < 20_000:
		return "Around a bucket. The cloud will survive."
	case ml < 300_000:
		return "Enough to refill a few jerrycans."
	}
	return "You could fill a kiddie pool. Please don't."
}
