package ui

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/zikabyte/slopdown/internal/logos"
)

// Slide 4: the top programming language. The whole slide takes its colors
// from the language, with its logo on the left. The logo draws in from the
// top, then the name types out and the share bar fills.
type languageSlide struct{}

func (languageSlide) Name() string            { return "language" }
func (languageSlide) Duration() time.Duration { return 2400 * time.Millisecond }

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
	langTotalH = 13
)

func (s languageSlide) Body(f Frame) string {
	p := s.Palette(f.Data)
	r := f.Data.Result
	c := newCanvas(f.W, f.H)

	x0 := (f.W - (logoPx + 5 + langTextW)) / 2
	y0 := max(0, (f.H-langTotalH)/2)
	c.centered(y0, "YOUR MOST VIBED PROGRAMMING LANGUAGE", p.Accent, true)

	ly := y0 + 3
	rows := int(clamp01(f.T/0.5)*logoPx + 0.5)
	drawLogo(logos.For(r.TopLanguage), c, x0, ly, rows)

	tx := x0 + logoPx + 5
	name := r.TopLanguage
	if name == "" {
		name = "—"
	}
	if f.T >= 0.5 {
		shown := bigName(name, langTextW)
		n := int(clamp01((f.T-0.5)/0.15) * float64(len([]rune(shown))))
		c.text(tx, ly+1, string([]rune(shown)[:n]), p.Accent, true)
	}

	share := r.LanguageShare
	if f.T >= 0.6 {
		fill := clamp01((f.T - 0.6) / 0.4)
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

	if f.T >= 1 {
		c.centered(y0+11, languageJoke(share, r.TopLanguage != ""), p.Dim, false)
	}
	return c.render(p)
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
