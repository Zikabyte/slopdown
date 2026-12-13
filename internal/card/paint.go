package card

import (
	"fmt"
	"image/color"
	"math"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
)

// painter draws in "design units": the layout is written for a fixed canvas
// (1080x1350, or 1200x627 for the wide cards) and the painter scales it to
// the real pixel size. Font sizes scale with it, so every size looks alike.
// It does the scaling itself instead of using the gg transform, because gg
// does not scale glyphs and the two would disagree.
type painter struct {
	dc     *gg.Context
	fonts  *fontSet
	s      float64 // pixels per design unit
	ox, oy float64 // where the design canvas starts, in pixels
	err    error   // the first font problem; checked once at the end
}

func (p *painter) x(v float64) float64 { return p.ox + v*p.s }
func (p *painter) y(v float64) float64 { return p.oy + v*p.s }

// face returns a font face for a size in design units.
func (p *painter) face(k kind, size float64) font.Face {
	f, err := p.fonts.face(k, size*p.s)
	if err != nil && p.err == nil {
		p.err = err
	}
	return f
}

func (p *painter) color(c color.Color) { p.dc.SetColor(c) }

// text draws s with its baseline at base. align is 0 for left, 0.5 for
// centered and 1 for right, measured from x.
func (p *painter) text(s string, x, base float64, f font.Face, c color.Color, align float64) {
	if f == nil || s == "" {
		return
	}
	p.dc.SetFontFace(f)
	p.color(c)
	w, _ := p.dc.MeasureString(s)
	p.dc.DrawString(s, p.x(x)-align*w, p.y(base))
}

// width is the width of s in design units.
func (p *painter) width(s string, f font.Face) float64 {
	if f == nil {
		return 0
	}
	p.dc.SetFontFace(f)
	w, _ := p.dc.MeasureString(s)
	return w / p.s
}

// fit returns the largest face, not above size and not below min, in which s
// is at most maxW wide, and the text to draw with it. Odd data (a very long
// model name, a 20-letter word) shrinks first and, when even the smallest
// size is too wide, loses its tail to an ellipsis instead of running off the
// card.
func (p *painter) fit(k kind, s string, size, min, maxW float64) (font.Face, string) {
	for size > min && p.width(s, p.face(k, size)) > maxW {
		size *= 0.94
	}
	size = math.Max(size, min)
	face := p.face(k, size)
	if p.width(s, face) > maxW {
		runes := []rune(s)
		for len(runes) > 1 && p.width(string(runes)+"…", face) > maxW {
			runes = runes[:len(runes)-1]
		}
		s = string(runes) + "…"
	}
	return face, s
}

// spaced draws s with a fixed gap between letters, like a wordmark.
func (p *painter) spaced(s string, x, base, pitch float64, f font.Face, c color.Color) {
	for i, r := range s {
		p.text(string(r), x+float64(i)*pitch, base, f, c, 0)
	}
}

// rect fills a rectangle. It reaches half a pixel further right and down, so
// two neighbouring block cells never leave a hairline between them.
func (p *painter) rect(x, y, w, h float64, fill color.Color) {
	p.dc.DrawRectangle(p.x(x), p.y(y), w*p.s+0.5, h*p.s+0.5)
	p.color(fill)
	p.dc.Fill()
}

// pixel fills a square of a pixel-art picture with a thin gap around it.
func (p *painter) pixel(x, y, size, gap float64, fill color.Color) {
	p.rect(x+gap, y+gap, size-2*gap, size-2*gap, fill)
}

// rounded fills a rounded rectangle.
func (p *painter) rounded(x, y, w, h, r float64, fill color.Color) {
	p.dc.DrawRoundedRectangle(p.x(x), p.y(y), w*p.s, h*p.s, r*p.s)
	p.color(fill)
	p.dc.Fill()
}

func (p *painter) roundedLine(x, y, w, h, r, width float64, c color.Color) {
	p.dc.DrawRoundedRectangle(p.x(x), p.y(y), w*p.s, h*p.s, r*p.s)
	p.dc.SetLineWidth(width * p.s)
	p.color(c)
	p.dc.Stroke()
}

func (p *painter) circle(cx, cy, r float64, c color.Color) {
	p.dc.DrawCircle(p.x(cx), p.y(cy), r*p.s)
	p.color(c)
	p.dc.Fill()
}

// glow paints a soft round light, strongest in the middle.
func (p *painter) glow(cx, cy, r float64, c color.Color, strength float64) {
	g := gg.NewRadialGradient(p.x(cx), p.y(cy), 0, p.x(cx), p.y(cy), r*p.s)
	g.AddColorStop(0, alpha(c, strength))
	g.AddColorStop(1, alpha(c, 0))
	p.dc.SetFillStyle(g)
	p.dc.DrawRectangle(0, 0, float64(p.dc.Width()), float64(p.dc.Height()))
	p.dc.Fill()
}

// dots paints the faint dot grid that sits behind everything, over the whole
// image, also the margin around a design canvas that does not fill it.
func (p *painter) dots(pitch float64, c color.Color) {
	step := pitch * p.s
	p.color(c)
	for y := step / 2; y < float64(p.dc.Height()); y += step {
		for x := step / 2; x < float64(p.dc.Width()); x += step {
			p.dc.DrawPoint(x, y, 1.4*p.s)
			p.dc.Fill()
		}
	}
}

// hex reads "#RRGGBB". The colors are constants in this package, so a typo
// shows up in the tests as a black patch, not as an error at run time.
func hex(s string) color.NRGBA {
	var r, g, b uint8
	fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b)
	return color.NRGBA{r, g, b, 255}
}

func alpha(c color.Color, a float64) color.NRGBA {
	r, g, b, _ := c.RGBA()
	return color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(math.Round(a * 255))}
}

func lerp(a, b color.NRGBA, t float64) color.NRGBA {
	f := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.NRGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

// ramp is a color at position t (0 to 1) along a list of stops.
func ramp(stops []color.NRGBA, t float64) color.NRGBA {
	t = math.Max(0, math.Min(1, t))
	pos := t * float64(len(stops)-1)
	i := int(pos)
	if i >= len(stops)-1 {
		return stops[len(stops)-1]
	}
	return lerp(stops[i], stops[i+1], pos-float64(i))
}
