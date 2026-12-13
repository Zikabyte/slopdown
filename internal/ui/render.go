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
	MinHeight = 20
)

// RenderFrame draws slide index of the deck into exactly w x h cells: the
// slide itself plus a one-line footer. t is the animation progress (0 to 1).
func RenderFrame(slides []Slide, d Data, index, w, h int, t float64) string {
	if w < MinWidth || h < MinHeight {
		return tooSmall(w, h)
	}
	if index < 0 || index >= len(slides) {
		return strings.TrimRight(strings.Repeat(strings.Repeat(" ", w)+"\n", h), "\n")
	}
	s := slides[index]
	p := s.Palette(d)

	body := s.Body(Frame{W: w, H: h - 1, T: clamp01(t), Data: d})
	return lipgloss.JoinVertical(lipgloss.Left,
		p.Center(w, h-1, body),
		footer(p, index, len(slides), w),
	)
}

// footer is the progress dots and key hints, one line wide w.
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
	line := dots.String()
	if gap := w - lipgloss.Width(line) - lipgloss.Width(hint) - 2; gap > 0 {
		left := gap / 2
		line = p.Blank(left+1) + line + p.Blank(gap-left+1) + hint
	}
	return lipgloss.Place(w, 1, lipgloss.Center, lipgloss.Center, line,
		lipgloss.WithWhitespaceStyle(p.Text()))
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
