package ui

import "image/color"

// blitPixels draws a w x h pixel picture on the canvas at (x, y). Two pixels
// stack in one cell with half-block characters, so the picture takes w
// columns and h/2 rows. at returns the color of a pixel, or nil for an empty
// one. Pixel rows at or beyond limit are skipped, which lets a slide reveal a
// picture from the top down.
//
// shadow, when not nil, is the color of drop-shadow pixels. A cell that holds
// only shadow is drawn as a light-shade character, so without colors the
// shadow stays visibly different from the picture instead of blobbing into it.
func blitPixels(c *canvas, x, y, w, h, limit int, shadow color.Color, at func(px, py int) color.Color) {
	get := func(px, py int) color.Color {
		if py >= limit || py >= h {
			return nil
		}
		return at(px, py)
	}
	for cy := 0; cy < h/2; cy++ {
		for cx := 0; cx < w; cx++ {
			top, bottom := get(cx, 2*cy), get(cx, 2*cy+1)
			isShadow := func(col color.Color) bool { return shadow != nil && col != nil && sameColor(col, shadow) }
			if (top != nil || bottom != nil) && (top == nil || isShadow(top)) && (bottom == nil || isShadow(bottom)) && shadow != nil {
				c.set(x+cx, y+cy, '░', shadow, false)
				continue
			}
			switch {
			case top == nil && bottom == nil:
			case top == nil:
				c.set(x+cx, y+cy, '▄', bottom, false)
			case bottom == nil:
				c.set(x+cx, y+cy, '▀', top, false)
			case sameColor(top, bottom):
				c.set(x+cx, y+cy, '█', top, false)
			default:
				c.setBG(x+cx, y+cy, '▀', top, bottom)
			}
		}
	}
}
