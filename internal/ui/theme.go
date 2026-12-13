package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Palette is the set of colors one slide lives in. Every slide has its own.
//
// Colors are written as truecolor. Bubble Tea downsamples them to the
// terminal's 256 or 16 colors and drops them for NO_COLOR, so slides must
// also carry meaning in shapes and characters, never in color alone.
type Palette struct {
	BG     color.Color // the whole frame is painted with this
	FG     color.Color // normal text
	Dim    color.Color // secondary text
	Accent color.Color // the slide's signature color
}

// on returns a style that draws fg on the palette background. Every piece of
// text goes through a style like this: a plain string would reset the
// background and leave a hole in the painted frame.
func (p Palette) on(fg color.Color) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(fg).Background(p.BG)
}

// Text is normal text on the slide background.
func (p Palette) Text() lipgloss.Style { return p.on(p.FG) }

// Muted is secondary text.
func (p Palette) Muted() lipgloss.Style { return p.on(p.Dim) }

// Accented is text in the signature color.
func (p Palette) Accented() lipgloss.Style { return p.on(p.Accent) }

// In is text in any color on the slide background.
func (p Palette) In(fg color.Color) lipgloss.Style { return p.on(fg) }

// Blank returns n spaces on the background, for gaps inside a styled line.
func (p Palette) Blank(n int) string {
	if n <= 0 {
		return ""
	}
	return p.Text().Render(spaces(n))
}

// Center puts block in the middle of a w x h area painted with the background.
// Lines of the block should already be aligned with each other.
func (p Palette) Center(w, h int, block string) string {
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, block,
		lipgloss.WithWhitespaceStyle(p.Text()))
}

func spaces(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = ' '
	}
	return string(b)
}

// hex is a readable way to write a color.
func hex(s string) color.Color { return lipgloss.Color(s) }
