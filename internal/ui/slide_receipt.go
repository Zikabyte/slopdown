package ui

import (
	"fmt"
	"image/color"
	"time"

	"github.com/zikabyte/slopdown/internal/stats"
)

// Slide 8: a till receipt. It prints line by line from the top, four items
// and a total, on a sheet of dark paper with torn edges.
type receiptSlide struct{}

var receiptPalette = Palette{
	BG:     hex("#0E0C09"),
	FG:     hex("#EDE3C6"),
	Dim:    hex("#9A907A"),
	Accent: hex("#FFC857"),
}

var receiptPaper = hex("#27211A")

func (receiptSlide) Name() string            { return "receipt" }
func (receiptSlide) Palette(Data) Palette    { return receiptPalette }
func (receiptSlide) Duration() time.Duration { return 2400 * time.Millisecond }

const (
	receiptWidth = 50
	receiptLines = 13 // header, rule, 4 items of 2 lines, rule, total, barcode
	receiptTotal = receiptLines + 4
)

// receiptItem is one line item: what it counts, the amount and the joke.
type receiptItem struct {
	label string
	value int
	days  bool // the amount is a number of days
	joke  string
}

func receiptItems(r stats.Result) []receiptItem {
	return []receiptItem{
		{"Times the AI apologized", r.Apologies, false, apologyJoke(r.Apologies)},
		{"Times you said thank you", r.Thanks, false, thanksJoke(r.Thanks)},
		{"Times you typed in ALL CAPS", r.AllCaps, false, capsJoke(r.AllCaps)},
		{"Your longest streak", r.LongestStreak, true, streakJoke(r.LongestStreak)},
	}
}

func (receiptSlide) Body(f Frame) string {
	p := receiptPalette
	r := f.Data.Result
	c := newCanvas(f.W, f.H)

	y0 := max(0, (f.H-receiptTotal)/2)
	c.centered(y0, "OTHER STATS FROM YOUR YEAR", p.Accent, true)

	rw := min(receiptWidth, f.W-4)
	rx := (f.W - rw) / 2
	top := y0 + 2
	ix, iw := rx+2, rw-4 // text area inside the paper

	// The paper feeds out as lines print.
	printed := int(clamp01(f.T/0.9)*float64(receiptLines) + 0.999)
	if f.T <= 0 {
		printed = 0
	}

	// Torn top edge, always there.
	edge := func(y int) {
		for x := 0; x < rw; x++ {
			ch := '▀'
			if x%2 == 1 {
				ch = '▄'
			}
			c.set(rx+x, y, ch, receiptPaper, false)
		}
	}
	edge(top)

	items := receiptItems(r)
	total := items[0].value + items[1].value + items[2].value

	// when returns how far a number has counted up, based on when its line
	// printed, so quantities tick up as their row appears.
	when := func(line int, v int) int {
		start := float64(line) / float64(receiptLines) * 0.9
		return int(float64(v)*clamp01((f.T-start)/0.12) + 0.5)
	}
	row := func(i int, left, right string, lf, rf color.Color, bold bool) {
		if i >= printed {
			return
		}
		y := top + 1 + i
		c.text(ix, y, left, lf, bold)
		c.text(ix+iw-len([]rune(right)), y, right, rf, true)
	}
	rule := func(i int) {
		if i < printed {
			c.text(ix, top+1+i, repeat("╌", iw), p.Dim, false)
		}
	}

	if printed > 0 {
		c.centered2(ix, iw, top+1, fmt.Sprintf("SLOPDOWN RECEIPT · %d", r.Year), p.Accent, true)
	}
	rule(1)
	for i, it := range items {
		line := 2 + 2*i
		n := when(line, it.value)
		qty := comma(n)
		if it.days {
			qty += dayUnit(n)
		}
		row(line, it.label, qty, p.FG, p.Accent, false)
		row(line+1, "  "+it.joke, "", p.Dim, p.Dim, false)
	}
	rule(10)
	// The total says what it adds up, if the amount leaves room for it.
	totalQty := comma(when(11, total))
	totalLabel := "TOTAL"
	for _, detail := range []string{"TOTAL  apologies + thank-yous + ALL CAPS", "TOTAL  apologies + thanks + CAPS", "TOTAL  without the streak"} {
		if len([]rune(detail))+2+len([]rune(comma(total))) <= iw {
			totalLabel = detail
			break
		}
	}
	row(11, totalLabel, totalQty, p.FG, p.Accent, true)
	if 12 < printed {
		drawBarcode(c, p, ix, top+1+12, iw)
	}

	c.paint(rx, top+1, rw, printed, receiptPaper)
	if printed >= receiptLines {
		edge(top + 1 + receiptLines)
	}
	return c.render(p)
}

// drawBarcode prints a barcode-looking row. It encodes nothing.
func drawBarcode(c *canvas, p Palette, x, y, w int) {
	bars := min(w-10, 36)
	start := x + (w-bars)/2
	for i := 0; i < bars; i++ {
		ch := ' '
		switch hash(i, 7, 0) % 4 {
		case 0, 1:
			ch = '█'
		case 2:
			ch = '▌'
		}
		c.set(start+i, y, ch, p.FG, false)
	}
}

func dayUnit(n int) string {
	if n == 1 {
		return " day"
	}
	return " days"
}

func apologyJoke(n int) string {
	switch {
	case n >= 50:
		return "Sorry for the inconvenience, again and again."
	case n >= 10:
		return "Polite, if not always correct."
	}
	return "Rarely sorry. Probably right."
}

func thanksJoke(n int) string {
	switch {
	case n == 0:
		return "Manners are optional. The AI does not mind."
	case n < 10:
		return "A rare moment of gratitude."
	}
	return "Well-mannered. The robots will remember."
}

func capsJoke(n int) string {
	switch {
	case n == 0:
		return "Calm. Admirably calm."
	case n < 10:
		return "A few outbursts. It happens."
	}
	return "The shift key has seen things."
}

func streakJoke(n int) string {
	switch {
	case n <= 1:
		return "A streak of one is just a day."
	case n < 7:
		return "Not quite a work week."
	case n < 30:
		return "A real habit. Respect."
	}
	return "Please go outside."
}
