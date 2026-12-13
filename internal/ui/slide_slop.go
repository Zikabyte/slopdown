package ui

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/zikabyte/slopdown/internal/stats"
)

// Slide 9, the finale: the Slop Index. A half-circle gauge fills from green
// to red up to the score while the number counts up, then the title decodes
// out of noise and the strongest ingredients of the score appear.
type slopSlide struct{}

func (slopSlide) Name() string            { return "slop" }
func (slopSlide) Duration() time.Duration { return 3200 * time.Millisecond }

// gaugeColors has 101 steps, one per score, from a light score to a heavy one.
var gaugeColors = gradientN(101,
	hex("#3DDC84"), hex("#FFD23F"), hex("#FF8A3D"), hex("#FF3B3B"), hex("#FF2E88"))

// The accent follows the score, so a light score is green and a heavy one
// is hot pink, with no per-title code.
func (slopSlide) Palette(d Data) Palette {
	score := min(100, max(0, d.Slop.Score))
	return Palette{
		BG:     hex("#130A1C"),
		FG:     hex("#F3E9FF"),
		Dim:    hex("#8A7A9E"),
		Accent: gaugeColors[score],
	}
}

const (
	gaugeR     = 20 // outer radius in pixels
	gaugeThick = 5
	gaugeW     = 2*gaugeR + 1
	gaugeRows  = gaugeR / 2 // terminal rows: two pixels per row
	slopFixedH = 1 + gaugeRows + 1 + 2 + 3
	slopGaps   = 3
)

var gaugeTrack = hex("#4A3D63")

func (s slopSlide) Body(f Frame) string {
	p := s.Palette(f.Data)
	sl := f.Data.Slop
	c := newCanvas(f.W, f.H)

	// On a short terminal the less important gaps go first.
	budget := min(slopGaps, max(0, f.H-slopFixedH))
	gap := func(i int) int {
		if budget > i {
			return 1
		}
		return 0
	}
	// gap(0) is between gauge and title, gap(1) before the ingredients and
	// gap(2) under the label.
	total := slopFixedH + budget
	y := max(0, (f.H-total)/2)

	c.centered(y, "YOUR SLOP INDEX", p.Accent, true)
	y += 1 + gap(2)

	fill := ease(clamp01(f.T / 0.65))
	drawGauge(c, p, (f.W-gaugeW)/2, y, float64(sl.Score)*fill/100)

	// The score in the middle of the gauge, counting up.
	shown := int(float64(sl.Score)*fill + 0.5)
	rows := digitRows(shown, len(itoa(sl.Score)))
	dw := len([]rune(rows[0]))
	for r := range rows {
		for col, ch := range []rune(rows[r]) {
			if ch != ' ' {
				c.set((f.W-dw)/2+col, y+gaugeRows-6+r, ch, p.FG, true)
			}
		}
	}
	c.centered(y+gaugeRows-1, "out of 100", p.Dim, false)
	y += gaugeRows + gap(0)

	drawTitle(c, p, f, y, sl.Title, sl.Score)
	y += 1

	// The description, wrapped to two lines at most.
	if f.T >= 0.85 {
		lines := balancedWrap(sl.Description, min(56, f.W-8), 2)
		shown := int(clamp01((f.T-0.85)/0.15) * float64(len(sl.Description)))
		for i, l := range lines {
			if i == 2 {
				break
			}
			n := min(len([]rune(l)), max(0, shown))
			c.centered(y+i, string([]rune(l)[:n]), p.FG, false)
			shown -= len([]rune(l)) + 1
		}
	}
	y += 2 + gap(1)

	// The ingredients that pushed the score up most.
	comps := sl.Strongest(3)
	width := 0
	for _, comp := range comps {
		width = max(width, len([]rune(ingredient(comp))))
	}
	for i, comp := range comps {
		if f.T < 0.88+0.04*float64(i) {
			break
		}
		line := ingredient(comp)
		c.text((f.W-width)/2, y+i, line, p.Dim, false)
		c.text((f.W-width)/2, y+i, strings.TrimSpace(line[:4]), p.Accent, true)
	}
	return c.render(p)
}

// ingredient is one line of the breakdown: the points an ingredient added,
// then its plain-words text, such as "+19  Days you used AI: 28%". The
// points are drawn separately in the accent color, so they get four cells.
func ingredient(c stats.Component) string {
	return fmt.Sprintf("%-4s%s", fmt.Sprintf("+%d", int(math.Round(c.Points))), c.Text)
}

// gaugePos tells whether a pixel is part of the ring and, if so, how far
// around the dial it sits (0 at the left end, 1 at the right end).
func gaugePos(px, py int) (float64, bool) {
	dx, dy := float64(px-gaugeR), float64(gaugeR)-(float64(py)+0.5)
	r := math.Hypot(dx, dy)
	if r > gaugeR+0.5 || r < gaugeR+0.5-gaugeThick {
		return 0, false
	}
	return (math.Pi - math.Atan2(dy, dx)) / math.Pi, true
}

// drawGauge draws the half-circle gauge. fill (0 to 1) is how far around it
// is lit. The empty track is drawn with a light-shade character and the lit
// part with solid blocks, so the fill reads even without colors. Lit parts
// take their color from their place on the dial, green on the left to hot
// pink on the right.
func drawGauge(c *canvas, p Palette, x, y int, fill float64) {
	for cy := 0; cy < gaugeR/2; cy++ {
		for cx := 0; cx < gaugeW; cx++ {
			_, a := gaugePos(cx, 2*cy)
			_, b := gaugePos(cx, 2*cy+1)
			if a || b {
				c.set(x+cx, y+cy, '░', gaugeTrack, false)
			}
		}
	}
	blitPixels(c, x, y, gaugeW, gaugeR, gaugeR, nil, func(px, py int) color.Color {
		pos, ok := gaugePos(px, py)
		if !ok || pos > fill {
			return nil
		}
		return gaugeColors[min(100, int(pos*100+0.5))]
	})
}

// drawTitle decodes the title out of noise, left to right, between two
// ornaments. A really heavy score gets sparkles.
func drawTitle(c *canvas, p Palette, f Frame, y int, title string, score int) {
	if f.T < 0.65 {
		return
	}
	runes := []rune(title)
	left, right := "══", "══"
	if score >= 80 {
		left, right = "*+", "+*"
		if int(f.T*8)%2 == 1 {
			left, right = "+*", "*+"
		}
	}
	width := len(runes) + 2*(len([]rune(left))+2)
	x := (f.W - width) / 2
	frame := int(f.T * 40)
	c.text(x, y, left, p.Dim, false)
	c.text(x+width-len([]rune(right)), y, right, p.Dim, false)
	for i, ch := range runes {
		resolveAt := 0.65 + float64(i)/float64(len(runes))*0.16
		col := x + len([]rune(left)) + 2 + i
		switch {
		case ch == ' ':
		case f.T >= resolveAt+0.04:
			c.set(col, y, ch, p.Accent, true)
		default:
			c.set(col, y, rune(rainGlyphs[hash(i, 9, frame)%uint32(len(rainGlyphs))]), p.Dim, false)
		}
	}
}

// wrap breaks text into lines of at most w characters at spaces.
func wrap(text string, w int) []string {
	var lines []string
	cur := ""
	for _, word := range strings.Fields(text) {
		switch {
		case cur == "":
			cur = word
		case len([]rune(cur))+1+len([]rune(word)) <= w:
			cur += " " + word
		default:
			lines = append(lines, cur)
			cur = word
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

// balancedWrap wraps text like wrap, but when it fits in at most maxLines it
// narrows the lines as far as it can, so a short last line like "job." does
// not hang under a full one.
func balancedWrap(text string, w, maxLines int) []string {
	lines := wrap(text, w)
	if len(lines) > maxLines {
		return lines
	}
	for narrower := w - 1; narrower > 0; narrower-- {
		next := wrap(text, narrower)
		if len(next) > maxLines {
			break
		}
		lines = next
	}
	return lines
}
