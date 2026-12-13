// Package logos holds the language logos and colors: small pixel pictures
// drawn by us (simplified, not official artwork), shared by the slideshow
// and the share card.
package logos

import (
	"image/color"
	"math"
	"strings"
)

// Language logos are 14x14 pixel pictures. Two pixels stack in one terminal
// cell with half-block characters, so a logo takes 14 columns and 7 rows.
// They are our own simplified drawings, not official artwork.
const Size = 14

type Logo struct {
	Px  [Size][Size]byte // color keys; 0 is empty
	Pal map[byte]color.Color
}

func newLogo() *Logo { return &Logo{Pal: map[byte]color.Color{}} }

func (l *Logo) set(x, y int, key byte) {
	if x >= 0 && y >= 0 && x < Size && y < Size {
		l.Px[y][x] = key
	}
}

// shape lights every pixel whose center satisfies in. Coordinates are in
// pixels with the logo's center at (7, 7).
func (l *Logo) shape(key byte, c color.Color, in func(x, y float64) bool) {
	l.Pal[key] = c
	for y := 0; y < Size; y++ {
		for x := 0; x < Size; x++ {
			if in(float64(x)+0.5, float64(y)+0.5) {
				l.Px[y][x] = key
			}
		}
	}
}

// rows copies a hand-drawn picture: each string is one row, '.' is empty.
func (l *Logo) rows(art []string) {
	for y, row := range art {
		for x := 0; x < len(row); x++ {
			if row[x] != '.' {
				l.set(x, y, row[x])
			}
		}
	}
}

// text draws s in the pixel font from (x0, y0).
func (l *Logo) text(key byte, s string, x0, y0 int) {
	for i, ch := range s {
		glyph, ok := PixFont[ch]
		if !ok {
			continue
		}
		for y, row := range glyph {
			for x := 0; x < len(row); x++ {
				if row[x] == '#' {
					l.set(x0+i*6+x, y0+y, key)
				}
			}
		}
	}
}

// centeredText draws s in the middle of the logo.
func (l *Logo) centeredText(key byte, s string) {
	n := len([]rune(s))
	l.text(key, s, (Size-(n*6-1))/2, 3)
}

func rgb(s string) color.Color { return hex(s) }

// HasDrawing reports whether a language has a drawing of its own, as opposed
// to the two-letter tile every other language gets.
func HasDrawing(lang string) bool {
	_, ok := logoBuilders[lang]
	return ok
}

// --- shapes ---------------------------------------------------------------

func square(l *Logo, key byte, c color.Color) {
	l.shape(key, c, func(x, y float64) bool {
		// Cut the four corners so it reads as a rounded tile.
		cx, cy := math.Abs(x-7), math.Abs(y-7)
		return !(cx > 6 && cy > 6)
	})
}

func hexagon(l *Logo, key byte, c color.Color) {
	l.shape(key, c, func(x, y float64) bool {
		dx, dy := math.Abs(x-7), math.Abs(y-7)
		return dx <= 6.1 && dy <= 7.1-dx/1.732
	})
}

func shield(l *Logo, left, right color.Color) {
	inShield := func(x, y float64) float64 { // half width at row y, or -1 outside
		switch {
		case y < 9.5:
			return 6.2
		case y < 14:
			return 6.2 - (y-9.5)*1.2
		}
		return -1
	}
	l.shape('a', left, func(x, y float64) bool { return math.Abs(x-7) <= inShield(x, y) && x < 7 })
	l.shape('b', right, func(x, y float64) bool { return math.Abs(x-7) <= inShield(x, y) && x >= 7 })
}

func inTri(px, py, ax, ay, bx, by, cx, cy float64) bool {
	d := func(x1, y1, x2, y2, x3, y3 float64) float64 { return (x1-x3)*(y2-y3) - (x2-x3)*(y1-y3) }
	d1, d2, d3 := d(px, py, ax, ay, bx, by), d(px, py, bx, by, cx, cy), d(px, py, cx, cy, ax, ay)
	neg := d1 < 0 || d2 < 0 || d3 < 0
	pos := d1 > 0 || d2 > 0 || d3 > 0
	return !(neg && pos)
}

// --- logos by language ----------------------------------------------------

func tile(bg, fg color.Color, text string) *Logo {
	l := newLogo()
	square(l, 'a', bg)
	l.Pal['t'] = fg
	l.centeredText('t', text)
	return l
}

func hexLogo(c color.Color, text string) *Logo {
	l := newLogo()
	hexagon(l, 'a', c)
	l.Pal['t'] = rgb("#FFFFFF")
	l.centeredText('t', text)
	return l
}

func shieldLogo(left, right color.Color, digit string) *Logo {
	l := newLogo()
	shield(l, left, right)
	l.Pal['t'] = rgb("#FFFFFF")
	l.text('t', digit, 4, 2)
	return l
}

func goLogo() *Logo {
	l := newLogo()
	l.Pal['a'] = rgb("#00ADD8")
	for _, y := range []int{4, 6, 8} {
		l.set(0, y, 'a')
		l.set(1, y, 'a')
	}
	l.text('a', "GO", 3, 3)
	return l
}

func pythonLogo() *Logo {
	l := newLogo()
	l.Pal = map[byte]color.Color{'b': rgb("#3776AB"), 'y': rgb("#FFD43B"), 'w': rgb("#FFFFFF")}
	for y := 0; y <= 8; y++ {
		for x := 0; x <= 8; x++ {
			if !((x == 0 || x == 8) && (y == 0 || y == 8)) {
				l.set(x, y, 'b')
			}
		}
	}
	// The yellow half sits on top of the blue one with a thin gap around it,
	// so the two read as interlocked.
	for y := 4; y <= 13; y++ {
		l.set(4, y, 0)
	}
	for x := 4; x <= 13; x++ {
		l.set(x, 4, 0)
	}
	for y := 5; y <= 13; y++ {
		for x := 5; x <= 13; x++ {
			if !((x == 5 || x == 13) && (y == 5 || y == 13)) {
				l.set(x, y, 'y')
			}
		}
	}
	l.set(2, 2, 'w')
	l.set(11, 11, 'w')
	return l
}

func rustLogo() *Logo {
	l := newLogo()
	// A solid gear with the R cut out of it, which reads better at this size
	// than a thin ring with a letter inside.
	l.shape('a', rgb("#DEA584"), func(x, y float64) bool {
		dx, dy := x-7, y-7
		r := math.Hypot(dx, dy)
		if r <= 5.9 {
			return true
		}
		if r <= 7.1 {
			ang := math.Atan2(dy, dx)
			k := math.Round(ang / (math.Pi / 4))
			return math.Abs(ang-k*math.Pi/4)*r < 1.7
		}
		return false
	})
	for y, row := range PixFont['R'] {
		for x := 0; x < len(row); x++ {
			if row[x] == '#' {
				l.set(4+x, 3+y, 0)
			}
		}
	}
	return l
}

func dartLogo() *Logo {
	l := newLogo()
	l.Pal = map[byte]color.Color{'l': rgb("#40C4FF"), 'd': rgb("#0175C2")}
	l.rows([]string{
		".......ll.....",
		"......llll....",
		".....llllld...",
		"....lllllldd..",
		"...llllllddd..",
		"..lllllldddd..",
		".llllllddddd..",
		".lllllddddd...",
		"..lllddddd....",
		"...llddddd....",
		"....ldddd.....",
		".....ddd......",
		"......d.......",
		"..............",
	})
	return l
}

func javaLogo() *Logo {
	l := newLogo()
	l.Pal = map[byte]color.Color{'o': rgb("#E76F00"), 'b': rgb("#5382A1")}
	l.rows([]string{
		"....o...o.....",
		".....o...o....",
		"....o...o.....",
		".....o...o....",
		"..............",
		"..bbbbbbbbb...",
		"..bbbbbbbbbbb.",
		"..bbbbbbbbb.bb",
		"..bbbbbbbbb.bb",
		"..bbbbbbbbbbb.",
		"...bbbbbbbb...",
		"....bbbbbb....",
		"..............",
		".bbbbbbbbbbbb.",
	})
	return l
}

func kotlinLogo() *Logo {
	l := newLogo()
	l.shape('p', rgb("#7F52FF"), func(x, y float64) bool { return x+y < 12 })
	l.shape('m', rgb("#C711E1"), func(x, y float64) bool { return x+y >= 12 && x+y < 15 })
	l.shape('o', rgb("#F88909"), func(x, y float64) bool { return x+y >= 15 && x < 14 && y < 14 })
	return l
}

func rubyLogo() *Logo {
	l := newLogo()
	gem := func(x, y float64) bool {
		switch {
		case y >= 1 && y < 5:
			return math.Abs(x-7) <= 4.2+(y-1)*0.75
		case y >= 5 && y < 14:
			return math.Abs(x-7) <= 6.4-(y-5)*0.72
		}
		return false
	}
	l.shape('r', rgb("#CC342D"), gem)
	l.shape('l', rgb("#F06A63"), func(x, y float64) bool { return gem(x, y) && y < 5 })
	l.shape('d', rgb("#9B1C1C"), func(x, y float64) bool { return gem(x, y) && y >= 7 && x > 7.5 })
	return l
}

func vueLogo() *Logo {
	l := newLogo()
	l.shape('g', rgb("#41B883"), func(x, y float64) bool { return inTri(x, y, 0.2, 0.5, 13.8, 0.5, 7, 13.5) })
	l.shape('d', rgb("#35495E"), func(x, y float64) bool { return inTri(x, y, 3.4, 0.5, 10.6, 0.5, 7, 7) })
	return l
}

func sqlLogo() *Logo {
	l := newLogo()
	l.Pal = map[byte]color.Color{'o': rgb("#F29111"), 'd': rgb("#B5600A")}
	l.rows([]string{
		"...oooooooo...",
		".oooooooooooo.",
		".oooooooooooo.",
		".oooooooooooo.",
		".oooooooooooo.",
		".dddddddddddd.",
		".oooooooooooo.",
		".oooooooooooo.",
		".dddddddddddd.",
		".oooooooooooo.",
		".oooooooooooo.",
		".oooooooooooo.",
		"..oooooooooo..",
		"....oooooo....",
	})
	return l
}

// badges are the short codes for languages with no drawing of their own.
var badgeCodes = map[string]string{
	"Jupyter Notebook": "JP", "Svelte": "SV", "Swift": "SW", "PHP": "PH",
	"Perl": "PL", "Lua": "LU", "R": "R", "Julia": "JL", "Zig": "ZG",
	"Nim": "NM", "Solidity": "SO", "Scala": "SC", "Elixir": "EX",
	"Erlang": "ER", "Haskell": "HS", "Clojure": "CJ", "Objective-C": "OC",
}

// logoBuilders are the languages with a drawing of their own.
var logoBuilders = map[string]func() *Logo{
	"Go":         goLogo,
	"Python":     pythonLogo,
	"JavaScript": func() *Logo { return tile(rgb("#F7DF1E"), rgb("#111111"), "JS") },
	"TypeScript": func() *Logo { return tile(rgb("#3178C6"), rgb("#FFFFFF"), "TS") },
	"Rust":       rustLogo,
	"Dart":       dartLogo,
	"Java":       javaLogo,
	"Kotlin":     kotlinLogo,
	"Ruby":       rubyLogo,
	"Vue":        vueLogo,
	"SQL":        sqlLogo,
	"HTML":       func() *Logo { return shieldLogo(rgb("#E34F26"), rgb("#EF652A"), "5") },
	"CSS":        func() *Logo { return shieldLogo(rgb("#1572B6"), rgb("#33A9DC"), "3") },
	"C":          func() *Logo { return hexLogo(rgb("#5C8DBC"), "C") },
	"C++":        func() *Logo { return hexLogo(rgb("#3A86D0"), "C+") },
	"C#":         func() *Logo { return hexLogo(rgb("#9B4F96"), "C#") },
	"Shell":      func() *Logo { return tile(rgb("#4EAA25"), rgb("#0B0B0B"), ">_") },
	"PowerShell": func() *Logo { return tile(rgb("#2671BE"), rgb("#FFFFFF"), ">_") },
}

// For returns the drawing for a language. Languages without one get a
// tile in the language color with a two-letter code, so every language
// still has a picture.
func For(lang string) *Logo {
	if build, ok := logoBuilders[lang]; ok {
		return build()
	}
	code, ok := badgeCodes[lang]
	if !ok {
		code = badgeCode(lang)
	}
	c := Color(lang)
	return tile(c, readableOn(c), code)
}

// badgeCode makes a code from the first two letters of an unknown name.
func badgeCode(name string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(name) {
		if r >= 'A' && r <= 'Z' {
			b.WriteRune(r)
			if b.Len() == 2 {
				break
			}
		}
	}
	if b.Len() == 0 {
		return "?"
	}
	return b.String()
}

// readableOn picks black or white text for a tile of color c.
func readableOn(c color.Color) color.Color {
	r, g, b, _ := c.RGBA()
	lum := 0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)
	if lum/65535 > 0.5 {
		return rgb("#111111")
	}
	return rgb("#FFFFFF")
}
