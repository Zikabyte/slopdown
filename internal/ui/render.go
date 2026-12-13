package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// The smallest terminal the slides are drawn for. Below it a friendly note
// asks for more room instead of a broken picture.
const (
	MinWidth  = 64
	MinHeight = 21
)

// RenderFrame draws slide index of the deck into exactly w x h cells: the
// slide itself plus the footer. t is the animation progress (0 to 1).
func RenderFrame(slides []Slide, d Data, index, w, h int, t float64) string {
	if w < MinWidth || h < MinHeight {
		return tooSmall(w, h)
	}
	if index < 0 || index >= len(slides) {
		return strings.TrimRight(strings.Repeat(strings.Repeat(" ", w)+"\n", h), "\n")
	}
	s := slides[index]
	p := s.Palette(d)

	body := s.Body(Frame{W: w, H: h - footerH, T: clamp01(t), Data: d})
	return lipgloss.JoinVertical(lipgloss.Left,
		p.Center(w, h-footerH, body),
		footer(p, index, len(slides), w),
	)
}

// footerH is how many rows the footer takes: the dots and hints, and one
// empty row under them so they do not sit on the edge of the terminal.
const footerH = 2

// footer is the progress dots and key hints, footerH rows of width w. The dots
// are centered on the screen, not in the room left of the hint, and the hint
// keeps two columns from the right edge. A hint that would run into the dots
// is left out.
func footer(p Palette, index, total, w int) string {
	var dots strings.Builder
	for i := 0; i < total; i++ {
		if i > 0 {
			dots.WriteString(p.Text().Render(" "))
		}
		if i == index {
			dots.WriteString(p.Accented().Render("●"))
		} else {
			dots.WriteString(p.Muted().Render("•"))
		}
	}
	hint := p.Muted().Render("←/→ move · q quit")
	dotsW, hintW := lipgloss.Width(dots.String()), lipgloss.Width(hint)

	left := max(0, (w-dotsW)/2)
	line := p.Blank(left) + dots.String()
	rest := w - left - dotsW
	if hintAt := w - 2 - hintW; hintAt >= left+dotsW+2 {
		line += p.Blank(hintAt-left-dotsW) + hint + p.Blank(2)
	} else {
		line += p.Blank(rest)
	}
	return lipgloss.JoinVertical(lipgloss.Left, line, p.Blank(w))
}

func tooSmall(w, h int) string {
	msg := fmt.Sprintf("This terminal is %dx%d.\nslopdown needs at least %dx%d.\nPlease make it bigger.", w, h, MinWidth, MinHeight)
	if w <= 0 || h <= 0 {
		return msg
	}
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, msg)
}

// Plain strips colors from a rendered frame, for tests and for printing a
// frame as text.
func Plain(s string) string { return ansi.Strip(s) }
