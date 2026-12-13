package ui

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/zikabyte/slopdown/internal/logos"
	"github.com/zikabyte/slopdown/internal/stats"
)

// Slide 4: the top three programming languages. The whole slide takes its
// colors from the winner, with its logo on the left. The logo draws in from
// the top, then the name types out and the share bar fills. The two runners-up
// follow underneath, each with its own logo and color.
type languageSlide struct{}

func (languageSlide) Name() string            { return "language" }
func (languageSlide) Duration() time.Duration { return 3400 * time.Millisecond }

// Palette is a very dark tint of the language color with the color itself as
// the accent, so Go feels cyan and Python blue without any slide-specific code.
func (languageSlide) Palette(d Data) Palette {
	c := langColor(d.Result.TopLanguage)
	bg := mix(c, hex("#000000"), 0.9)
	fg := hex("#EDEDED")
	return Palette{BG: bg, FG: fg, Dim: mix(fg, bg, 0.5), Accent: c}
}

// mix blends a toward b; t is the share of b (0 to 1).
func mix(a, b color.Color, t float64) color.Color {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	f := func(x, y uint32) uint8 { return uint8((float64(x)*(1-t) + float64(y)*t) / 257) }
	return color.RGBA{f(ar, br), f(ag, bg), f(ab, bb), 255}
}

const (
	langBarW   = 24
	langTextW  = 30
	langTotalH = 13 // the winner alone: title, logo, joke

	// A runner-up is a logo with its rank, name, share and bar to the right.
	// Two of them side by side fit in the 64 columns of the smallest terminal.
	runTextW  = 14
	runColW   = logoPx + 2 + runTextW
	runGap    = 2
	runBarW   = runTextW
	langFullH = 20 // with the runners-up
)

func (s languageSlide) Body(f Frame) string {
	p := s.Palette(f.Data)
	r := f.Data.Result
	c := newCanvas(f.W, f.H)

	// The runners-up need a taller terminal; a short one keeps just the winner.
	var runners []stats.LanguageShare
	if len(r.TopLanguages) > 1 && f.H >= langFullH+2 {
		runners = r.TopLanguages[1:]
	}
	totalH := langTotalH
	if len(runners) > 0 {
		totalH = langFullH
	}

	x0 := (f.W - (logoPx + 5 + langTextW)) / 2
	y0 := max(0, (f.H-totalH)/2)
	title := "YOUR MOST VIBED PROGRAMMING LANGUAGE"
	if len(runners) > 0 {
		title = "YOUR MOST VIBED PROGRAMMING LANGUAGES"
	}
	c.centered(y0, title, p.Accent, true)

	ly := y0 + 3
	rows := int(clamp01(f.T/0.35)*logoPx + 0.5)
	drawLogo(logos.For(r.TopLanguage), c, x0, ly, rows)

	tx := x0 + logoPx + 5
	name := r.TopLanguage
	if name == "" {
		name = "—"
	}
	if f.T >= 0.35 {
		shown := bigName(name, langTextW)
		n := int(clamp01((f.T-0.35)/0.1) * float64(len([]rune(shown))))
		c.text(tx, ly+1, string([]rune(shown)[:n]), p.Accent, true)
	}

	share := r.LanguageShare
	if f.T >= 0.4 {
		fill := clamp01((f.T - 0.4) / 0.3)
		filled := int(share*fill*langBarW + 0.5)
		for i := 0; i < langBarW; i++ {
			if i < filled {
				c.set(tx+i, ly+3, '█', p.Accent, false)
			} else {
				c.set(tx+i, ly+3, '░', p.Dim, false)
			}
		}
		if r.TopLanguage == "" {
			c.text(tx, ly+4, "No code edits found", p.FG, false)
		} else {
			c.text(tx, ly+4, fmt.Sprintf("%d%% of your file edits", int(share*fill*100+0.5)), p.FG, false)
			c.text(tx, ly+5, fmt.Sprintf("%s edits in total", comma(r.LanguageEdits)), p.Dim, false)
		}
	}

	if len(runners) > 0 {
		s.drawRunners(c, f, p, runners, y0+11)
	}

	if f.T >= 1 {
		jokeY := y0 + 11
		if len(runners) > 0 {
			jokeY = y0 + langFullH - 1 // one empty row under the runners-up logos
		}
		c.centered(jokeY, languageJoke(share, r.TopLanguage != ""), p.Dim, false)
	}
	return c.render(p)
}

// drawRunners draws the second and third language side by side from row y.
// Their logos draw in from the top at 60% to 85% of the slide, then the text
// and the bars show up.
func (languageSlide) drawRunners(c *canvas, f Frame, p Palette, runners []stats.LanguageShare, y int) {
	total := len(runners)*runColW + (len(runners)-1)*runGap
	x := (f.W - total) / 2
	rows := int(clamp01((f.T-0.6)/0.25)*logoPx + 0.5)
	for i, run := range runners {
		cx := x + i*(runColW+runGap)
		drawLogo(logos.For(run.Name), c, cx, y, rows)
		if f.T < 0.75 {
			continue
		}
		col := langColor(run.Name)
		tx := cx + logoPx + 2
		c.text(tx, y+1, fmt.Sprintf("#%d", i+2), p.Dim, false)
		c.text(tx, y+2, ellipsize(run.Name, runTextW), col, true)
		fill := clamp01((f.T - 0.75) / 0.25)
		filled := int(run.Share*fill*runBarW + 0.5)
		for b := 0; b < runBarW; b++ {
			if b < filled {
				c.set(tx+b, y+4, '█', col, false)
			} else {
				c.set(tx+b, y+4, '░', p.Dim, false)
			}
		}
		c.text(tx, y+5, fmt.Sprintf("%d%% of edits", int(run.Share*fill*100+0.5)), p.FG, false)
	}
}

// ellipsize cuts a name that is too wide and ends it with an ellipsis.
func ellipsize(s string, width int) string {
	r := []rune(s)
	if len(r) <= width {
		return s
	}
	return string(r[:width-1]) + "…"
}

// bigName spaces the capitals of a name out when it fits, so it reads as a
// title: "GO" becomes "G O". A name that is too long stays as it is.
func bigName(name string, width int) string {
	up := strings.ToUpper(name)
	runes := []rune(up)
	if len(runes)*2-1 > width {
		return name
	}
	parts := make([]string, len(runes))
	for i, r := range runes {
		parts[i] = string(r)
	}
	return strings.Join(parts, " ")
}

// languageJoke is the one-line commentary, picked by how much one language
// dominates.
func languageJoke(share float64, found bool) string {
	switch {
	case !found:
		return "Lots of talking, no typing."
	case share >= 0.6:
		return "Basically a one-language person."
	case share >= 0.35:
		return "A clear favorite, with guest appearances."
	}
	return "A polyglot, or just indecisive."
}
