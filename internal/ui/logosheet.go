package ui

import (
	"strings"

	"github.com/zikabyte/slopdown/internal/logos"
)

// LogoSheet draws every given language's logo in a grid, for the debug build's
// logo audit. A name ending in "*" has no drawing of its own and shows the
// two-letter tile.
func LogoSheet(langs []string, w int) string {
	p := Palette{BG: hex("#0D0D0D"), FG: hex("#E6E6E6"), Dim: hex("#808080"), Accent: hex("#39D353")}
	const cellW, cellH = logoPx + 6, logoPx/2 + 2
	cols := max(1, w/cellW)
	rows := (len(langs) + cols - 1) / cols
	c := newCanvas(cols*cellW, max(1, rows)*cellH)
	for i, lang := range langs {
		x, y := (i%cols)*cellW+3, (i/cols)*cellH
		drawLogo(logos.For(lang), c, x, y, logoPx)
		name := lang
		if !logos.HasDrawing(lang) {
			name += "*"
		}
		if r := []rune(name); len(r) > cellW-1 {
			name = string(r[:cellW-1])
		}
		c.text(x+(logoPx-len([]rune(name)))/2, y+logoPx/2+1, name, langColor(lang), false)
	}
	return strings.TrimRight(c.render(p), "\n")
}

// LogoKeys dumps a logo as text, one character per pixel: the color key, or a
// dot for an empty pixel. It shows the exact shape without any colors.
func LogoKeys(lang string) string {
	l := logos.For(lang)
	var b strings.Builder
	for y := 0; y < logoPx; y++ {
		for x := 0; x < logoPx; x++ {
			if key := l.Px[y][x]; key != 0 {
				b.WriteByte(key)
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}
