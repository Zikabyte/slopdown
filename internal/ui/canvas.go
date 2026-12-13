package ui

import (
	"image/color"
	"strings"
)

// cell is one character of a canvas. A zero ch or a space is a blank cell.
type cell struct {
	ch   rune
	fg   color.Color
	bg   color.Color // nil means the slide background
	bold bool
}

// canvas is a grid of cells, for slides that layer things on top of each
// other (rain behind text, say). Lines made from joined strings cannot do
// that, since the later text would have to be cut into the earlier one.
type canvas struct {
	w, h  int
	cells []cell
}

func newCanvas(w, h int) *canvas {
	return &canvas{w: w, h: h, cells: make([]cell, w*h)}
}

func (c *canvas) set(x, y int, ch rune, fg color.Color, bold bool) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	c.cells[y*c.w+x] = cell{ch: ch, fg: fg, bold: bold}
}

// setBG is set with a background color, for half-block pixels that need two
// colors in one cell.
func (c *canvas) setBG(x, y int, ch rune, fg, bg color.Color) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	c.cells[y*c.w+x] = cell{ch: ch, fg: fg, bg: bg}
}

// paint gives every cell of a rectangle a background color unless it already
// has one, so a "sheet of paper" can sit behind text that was drawn without
// caring about it.
func (c *canvas) paint(x, y, w, h int, bg color.Color) {
	for r := y; r < y+h; r++ {
		for col := x; col < x+w; col++ {
			if col < 0 || r < 0 || col >= c.w || r >= c.h {
				continue
			}
			cl := &c.cells[r*c.w+col]
			if cl.bg == nil {
				cl.bg = bg
			}
			if cl.ch == 0 {
				cl.ch = ' '
			}
		}
	}
}

// text draws s from (x, y). Spaces overwrite what was there.
func (c *canvas) text(x, y int, s string, fg color.Color, bold bool) {
	for i, ch := range []rune(s) {
		c.set(x+i, y, ch, fg, bold)
	}
}

// centered draws s in the middle of row y.
func (c *canvas) centered(y int, s string, fg color.Color, bold bool) {
	c.text((c.w-len([]rune(s)))/2, y, s, fg, bold)
}

// clear blanks a rectangle.
func (c *canvas) clear(x, y, w, h int) {
	for r := y; r < y+h; r++ {
		for col := x; col < x+w; col++ {
			c.set(col, r, ' ', nil, false)
		}
	}
}

func sameColor(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}

// render turns the grid into styled lines. Runs of cells with the same style
// share one escape sequence, and blanks carry the palette background, so the
// frame has no holes.
func (c *canvas) render(p Palette) string {
	rows := make([]string, c.h)
	for y := 0; y < c.h; y++ {
		var b strings.Builder
		x := 0
		for x < c.w {
			first := c.cells[y*c.w+x]
			end := x + 1
			if isBlank(first) {
				for end < c.w && isBlank(c.cells[y*c.w+end]) {
					end++
				}
				b.WriteString(p.Blank(end - x))
			} else {
				run := []rune{first.ch}
				for end < c.w {
					n := c.cells[y*c.w+end]
					if isBlank(n) || n.bold != first.bold || !sameColor(n.fg, first.fg) || !sameColor(n.bg, first.bg) {
						break
					}
					run = append(run, n.ch)
					end++
				}
				fg := first.fg
				if fg == nil {
					fg = p.FG
				}
				style := p.In(fg)
				if first.bg != nil {
					style = style.Background(first.bg)
				}
				if first.bold {
					style = style.Bold(true)
				}
				b.WriteString(style.Render(string(run)))
			}
			x = end
		}
		rows[y] = b.String()
	}
	return strings.Join(rows, "\n")
}

// A cell with a background color is drawn even when it holds only a space.
func isBlank(c cell) bool { return (c.ch == 0 || c.ch == ' ') && c.bg == nil }

// hash mixes three ints into a stable pseudo-random number. Slides must be
// pure functions of the Frame, so "random" effects come from this instead of
// a random generator.
func hash(a, b, c int) uint32 {
	h := uint32(a)*0x9E3779B1 ^ uint32(b)*0x85EBCA77 ^ uint32(c)*0xC2B2AE3D
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	h *= 0x297A2D39
	h ^= h >> 15
	return h
}
