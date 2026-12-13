package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

// line is one row of a slide: styled text plus its width in cells.
//
// Slides build their picture from lines of equal width so every cell of the
// frame is painted with the palette background. lipgloss.JoinHorizontal would
// pad with unstyled spaces and punch holes in the background.
type line = string

// padTo appends blanks until the line is w cells wide.
func (p Palette) padTo(l line, w int) line {
	return l + p.Blank(w-lipgloss.Width(l))
}

// centerLine puts l in the middle of a w-wide row.
func (p Palette) centerLine(l line, w int) line {
	gap := w - lipgloss.Width(l)
	if gap <= 0 {
		return l
	}
	left := gap / 2
	return p.Blank(left) + l + p.Blank(gap-left)
}

// stack centers every line in the widest one and joins them into a block.
func (p Palette) stack(lines []line) string {
	w := 0
	for _, l := range lines {
		w = max(w, lipgloss.Width(l))
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = p.centerLine(l, w)
	}
	return strings.Join(out, "\n")
}

// beside puts two blocks next to each other, vertically centered, with gap
// blank cells between them.
func (p Palette) beside(a, b []line, gap int) []line {
	wa, wb := blockWidth(a), blockWidth(b)
	rows := max(len(a), len(b))
	a = p.vcenter(a, wa, rows)
	b = p.vcenter(b, wb, rows)
	out := make([]line, rows)
	for i := range out {
		out[i] = p.padTo(a[i], wa) + p.Blank(gap) + p.padTo(b[i], wb)
	}
	return out
}

func (p Palette) vcenter(l []line, w, rows int) []line {
	if len(l) >= rows {
		return l
	}
	top := (rows - len(l)) / 2
	out := make([]line, 0, rows)
	for i := 0; i < top; i++ {
		out = append(out, p.Blank(w))
	}
	out = append(out, l...)
	for len(out) < rows {
		out = append(out, p.Blank(w))
	}
	return out
}

func blockWidth(l []line) int {
	w := 0
	for _, s := range l {
		w = max(w, lipgloss.Width(s))
	}
	return w
}

// gradient returns n colors from a to b.
func gradient(n int, a, b color.Color) []color.Color {
	if n <= 1 {
		return []color.Color{a}
	}
	return lipgloss.Blend1D(n, a, b)
}

// gradientN returns n colors spread evenly over the given stops.
func gradientN(n int, stops ...color.Color) []color.Color {
	return lipgloss.Blend1D(n, stops...)
}
