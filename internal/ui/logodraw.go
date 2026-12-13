package ui

import (
	"image/color"

	"github.com/zikabyte/slopdown/internal/logos"
)

// The logos live in their own package so the share card can use them too;
// this file is the slideshow's side of it.
const logoPx = logos.Size

var pixFont = logos.PixFont

func langColor(lang string) color.Color { return logos.Color(lang) }

// drawLogo puts a language logo on the canvas at (x, y). Only the first rows
// pixel rows are shown, which lets a slide reveal the logo from the top down.
func drawLogo(l *logos.Logo, c *canvas, x, y, rows int) {
	blitPixels(c, x, y, logoPx, logoPx, rows, nil, func(px, py int) color.Color {
		if key := l.Px[py][px]; key != 0 {
			return l.Pal[key]
		}
		return nil
	})
}
