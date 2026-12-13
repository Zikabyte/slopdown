package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
)

// Slide 1: an hourglass drains while block digits count up to the total.
// Amber on charcoal, like old lamplight on a desk.
type hoursSlide struct{}

var hoursPalette = Palette{
	BG:     hex("#14110F"),
	FG:     hex("#E8DCC8"),
	Dim:    hex("#8A7A62"),
	Accent: hex("#F5A623"),
}

var (
	hoursDeep  = hex("#E8590C")
	hoursGlass = hex("#B8860B")
)

func (hoursSlide) Name() string            { return "hours" }
func (hoursSlide) Palette(Data) Palette    { return hoursPalette }
func (hoursSlide) Duration() time.Duration { return 1800 * time.Millisecond }

func (hoursSlide) Body(f Frame) string {
	p := hoursPalette
	hours := f.Data.Result.Hours
	// The counter and the sand share one progress value, so they finish
	// together.
	prog := ease(f.T)

	shown := int(math.Round(hours * prog))
	final := int(math.Round(hours))

	glass := hourglass(p, prog, int(f.T*60))
	digits := hoursDigits(p, shown, final)
	row := p.beside(glass, digits, 7)

	label := p.In(p.Accent).Bold(true).Render("HOURS SPENT WITH AI THIS YEAR")

	// The commentary appears once the count has landed. Blank lines keep the
	// layout from jumping when it does.
	comment, joke := p.Blank(1), p.Blank(1)
	if f.T >= 1 {
		comment = p.Text().Render(moviesLine(hours))
		joke = p.Muted().Render("You could have watched them. You prompted instead.")
	}

	lines := []line{label, p.Blank(1)}
	lines = append(lines, row...)
	lines = append(lines, p.Blank(1), comment, joke)
	return p.stack(lines)
}

// moviesLine turns hours into the friendly comparison. A film is about two
// hours.
func moviesLine(hours float64) string {
	n := int(math.Round(hours / 2))
	switch {
	case n < 1:
		return "less than one movie"
	case n == 1:
		return "about 1 movie"
	}
	return fmt.Sprintf("about %d movies", n)
}

// hoursDigits draws "~ 412 h": block digits with a small tilde in front and
// an h behind, so the number reads as an estimate in hours.
func hoursDigits(p Palette, shown, final int) []line {
	field := len(itoa(final))
	rows := digitRows(shown, field)
	width := field*digitW + (field-1)*digitGap
	colors := gradient(width, p.Accent, hoursDeep)

	out := make([]line, digitH)
	for r := range rows {
		var s string
		for c, ch := range []rune(rows[r]) {
			if ch == ' ' {
				s += p.Blank(1)
				continue
			}
			s += p.In(colors[c]).Render(string(ch))
		}
		prefix, suffix := p.Blank(2), p.Blank(2)
		if r == digitH/2 {
			prefix = p.Muted().Render("~") + p.Blank(1)
		}
		if r == digitH-1 {
			suffix = p.Blank(1) + p.Muted().Render("h")
		}
		out[r] = prefix + s + suffix
	}
	return out
}

// The hourglass is 13 cells wide and 13 rows tall: two caps, two bulbs of
// five rows and a neck. Each bulb holds 25 grains.
const (
	glassW    = 13
	bulbRows  = 5
	bulbGrain = 9 + 7 + 5 + 3 + 1
)

// hourglass draws the glass with sand according to progress (0 everything on
// top, 1 everything drained). frame flips the falling stream between two
// glyphs.
func hourglass(p Palette, progress float64, frame int) []line {
	glass := p.In(hoursGlass)
	sand := p.In(p.Accent)

	bottom := int(math.Round(bulbGrain * clamp01(progress)))
	top := bulbGrain - bottom

	// Sand in the top bulb settles at the neck, so it fills the narrow rows
	// first. In the bottom bulb it piles up from the base, widest row first.
	topFill := fill(top, [bulbRows]int{1, 3, 5, 7, 9})
	bottomFill := fill(bottom, [bulbRows]int{9, 7, 5, 3, 1})

	out := make([]line, 0, 2*bulbRows+3)
	out = append(out, glass.Render("╔"+repeat("═", glassW-2)+"╗"))

	// Top bulb, widest row first. Row r is 9-2r wide and holds the grains
	// that were filled for the width index bulbRows-1-r.
	for r := 0; r < bulbRows; r++ {
		out = append(out, bulbRow(p, glass, sand, 9-2*r, topFill[bulbRows-1-r], "╲", "╱"))
	}

	// Neck: a stream while sand is falling, an X when idle.
	neck := glass.Render("╳")
	if top > 0 && bottom < bulbGrain && progress > 0 {
		g := "│"
		if frame%2 == 1 {
			g = "╎"
		}
		neck = sand.Render(g)
	}
	out = append(out, p.Blank(glassW/2)+neck+p.Blank(glassW/2))

	// Bottom bulb, narrowest row first. The pile gets deeper in color toward
	// the base, like sand packed under its own weight.
	deep := gradient(bulbRows, p.Accent, hoursDeep)
	for r := 0; r < bulbRows; r++ {
		layer := p.In(deep[bulbRows-1-r])
		out = append(out, bulbRow(p, glass, layer, 1+2*r, bottomFill[bulbRows-1-r], "╱", "╲"))
	}

	out = append(out, glass.Render("╚"+repeat("═", glassW-2)+"╝"))
	return out
}

// fill spreads n grains over five rows, taking the rows in the order of
// widths. The result is indexed in that same order.
func fill(n int, widths [bulbRows]int) [bulbRows]int {
	var rows [bulbRows]int
	for i, w := range widths {
		rows[i] = min(n, w)
		n -= rows[i]
	}
	return rows
}

// bulbRow draws one row of a bulb: walls, then iw cells of which filled hold
// sand. Sand is centered in the row; a row that is only partly full gets the
// lighter glyph, which reads as the loose surface of the pile.
func bulbRow(p Palette, wall, sand lipgloss.Style, iw, filled int, l, r string) line {
	margin := (glassW - iw - 2) / 2
	glyph := "▒"
	if filled < iw {
		glyph = "░"
	}
	inner := p.Blank(iw)
	if filled > 0 {
		gap := (iw - filled) / 2
		inner = p.Blank(gap) + sand.Render(repeat(glyph, filled)) + p.Blank(iw-filled-gap)
	}
	return p.Blank(margin) + wall.Render(l) + inner + wall.Render(r) + p.Blank(margin)
}

func repeat(s string, n int) string { return strings.Repeat(s, n) }
