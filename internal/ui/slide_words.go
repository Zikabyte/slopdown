package ui

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/zikabyte/slopdown/internal/stats"
)

// Slide 6: a poster. The most-used word is set in giant pixel letters with a
// drop shadow, a tilted stamp counts how often it came up, and the second and
// third words sit smaller underneath. Hot magenta and cream on deep plum.
type wordsSlide struct{}

var wordsPalette = Palette{
	BG:     hex("#170A1D"),
	FG:     hex("#F4E6CC"),
	Dim:    hex("#A58BA9"),
	Accent: hex("#FF2D95"),
}

// The drop shadow behind the giant letters.
var wordsShadow = hex("#6B2A5E")

func (wordsSlide) Name() string            { return "words" }
func (wordsSlide) Palette(Data) Palette    { return wordsPalette }
func (wordsSlide) Duration() time.Duration { return 2400 * time.Millisecond }

const wordsGiantRows = 8 // terminal rows reserved for the giant word

func (wordsSlide) Body(f Frame) string {
	p := wordsPalette
	c := newCanvas(f.W, f.H)
	words := f.Data.Result.TopWords

	const totalH = 16
	y0 := max(0, (f.H-totalH)/2)
	c.centered(y0, "YOUR MOST-USED WORDS IN PROMPTS", p.FG, true)

	if len(words) == 0 {
		c.centered(y0+6, "No words to show. Your prompts were all stopwords.", p.Dim, false)
		return c.render(p)
	}

	// The runners-up come first: #3, then #2, then the winner slams in.
	small := y0 + 2 + wordsGiantRows + 2
	if len(words) > 2 && f.T >= 0.10 {
		drawRunnerUp(c, p, words[2].Word, words[2].Count, 3, f, small, 1)
	}
	if len(words) > 1 && f.T >= 0.30 {
		drawRunnerUp(c, p, words[1].Word, words[1].Count, 2, f, small, 0)
	}
	if f.T >= 0.50 {
		drawGiant(c, p, words[0], f, y0+2)
	}
	if f.T >= 1 {
		c.centered(small+4, wordsJoke(words[0].Word), p.Dim, false)
	}
	return c.render(p)
}

// drawRunnerUp draws a smaller word with its rank and count. slot 0 is the
// left column and 1 the right.
func drawRunnerUp(c *canvas, p Palette, word string, count, rank int, f Frame, y, slot int) {
	const colW, gap = 26, 6
	x := (f.W-(2*colW+gap))/2 + slot*(colW+gap)
	c.text(x, y-1, repeat("━", colW), wordsShadow, false)
	c.text(x, y, fmt.Sprintf("#%d", rank), p.Accent, true)
	c.text(x+4, y, strings.ToUpper(word), p.FG, true)
	c.text(x+4, y+1, fmt.Sprintf("%s times", comma(count)), p.Dim, false)
}

// drawGiant draws the winner: giant letters popping in one by one, then the
// stamp. When the word is too wide for pixel letters it falls back to plain
// bold text.
func drawGiant(c *canvas, p Palette, w stats.WordCount, f Frame, y int) {
	word := strings.ToUpper(w.Word)
	n := len([]rune(word))
	final := comma(w.Count)
	stampW := max(len(final)+4, 9) + 2 + 2 // box plus the lean

	// Pick the biggest letters that fit, with the stamp beside the word if
	// there is room for it.
	scale, withStamp := 0, false
	for _, s := range []int{2, 1} {
		wordW := n * 6 * s
		switch {
		case wordW+3+stampW <= f.W-2:
			scale, withStamp = s, true
		case wordW <= f.W-2:
			scale = s
		}
		if scale != 0 {
			break
		}
	}
	if scale == 0 {
		// Too long for pixel letters at all.
		c.centered(y+3, word, p.Accent, true)
		c.centered(y+5, final+" times", p.FG, true)
		return
	}

	wordW := n * 6 * scale
	groupW := wordW
	if withStamp {
		groupW += 3 + stampW
	}
	x0 := (f.W - groupW) / 2
	shown := int(clamp01((f.T-0.5)/0.25)*float64(n) + 0.999)
	glyphs := make([][7]string, n)
	for i, ch := range word {
		glyphs[i] = pixFont[ch]
	}

	lit := func(px, py int) bool {
		if px < 0 || py < 0 {
			return false
		}
		li := px / (6 * scale)
		lc, lr := (px%(6*scale))/scale, py/scale
		return li < shown && lc < 5 && lr < 7 && glyphs[li][lr][lc] == '#'
	}
	rows := 4 * scale
	top := y + (wordsGiantRows-rows)/2
	blitPixels(c, x0, top, wordW, 8*scale, 8*scale, wordsShadow, func(px, py int) color.Color {
		switch {
		case lit(px, py):
			return p.Accent
		case lit(px-scale, py-scale): // the drop shadow
			return wordsShadow
		}
		return nil
	})

	if f.T < 0.78 {
		return
	}
	k := ease(clamp01((f.T - 0.78) / 0.22))
	shownCount := comma(int(float64(w.Count)*k + 0.5))
	if withStamp {
		drawStamp(c, p, x0+wordW+3, y+1, shownCount, stampW-4)
	} else {
		// No room beside the word: a one-line stamp under its right end.
		line := "[ " + shownCount + " times ]"
		c.text(x0+wordW-len([]rune(line)), y+wordsGiantRows, line, p.Accent, true)
	}
}

// drawStamp draws a boxed count that leans to the right, like a rubber stamp
// pressed on the poster at an angle.
func drawStamp(c *canvas, p Palette, x, y int, count string, inner int) {
	lines := []string{
		"┏" + repeat("━", inner) + "┓",
		"┃" + centerIn(count, inner) + "┃",
		"┃" + centerIn("TIMES", inner) + "┃",
		"┗" + repeat("━", inner) + "┛",
	}
	lean := []int{2, 1, 1, 0}
	for i, l := range lines {
		c.text(x+lean[i], y+i, l, p.Accent, true)
	}
}

// centerIn pads s with spaces to width w, centered.
func centerIn(s string, w int) string {
	gap := w - len([]rune(s))
	if gap <= 0 {
		return s
	}
	return spaces(gap/2) + s + spaces(gap-gap/2)
}

// wordsJoke is the one-line commentary under the poster. A few common words
// get their own line.
func wordsJoke(word string) string {
	switch word {
	case "please":
		return "Polite to the machine, just in case."
	case "fix":
		return "Something is always broken."
	case "refactor":
		return "Never finished, always starting."
	case "test", "tests":
		return "Trust, but verify."
	case "add":
		return "Always adding, never deleting."
	}
	return "Not a large vocabulary, but a loyal one."
}
