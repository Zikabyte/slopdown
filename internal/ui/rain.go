package ui

import (
	"image/color"
	"math"
)

const rainGlyphs = "01ABCDEF23456789:<>=+*#$%&@"

// rain draws falling code onto the canvas. density (0 to 1) is the share of
// columns that have a drop, t moves the drops down. Each column has its own
// speed, tail length and starting point, all derived from the column number,
// so the picture is the same every time for the same t.
func (c *canvas) rain(t, density float64, head color.Color, trail []color.Color) {
	frame := int(t * 40)
	travel := float64(2 * c.h)
	for x := 0; x < c.w; x++ {
		if float64(hash(x, 1, 0)%100) >= density*100 {
			continue
		}
		speed := 0.7 + float64(hash(x, 2, 0)%100)/100
		tail := 5 + int(hash(x, 3, 0)%8)
		cycle := float64(c.h + tail + int(hash(x, 4, 0)%10))
		pos := math.Mod(float64(hash(x, 5, 0)%1000)/1000*cycle+speed*t*travel, cycle)
		headY := int(pos)
		for d := 0; d <= tail; d++ {
			y := headY - d
			if y < 0 || y >= c.h {
				continue
			}
			var ch rune
			var fg color.Color
			if d == 0 {
				ch = rune(rainGlyphs[hash(x, y, frame)%uint32(len(rainGlyphs))])
				fg = head
			} else {
				ch = rune(rainGlyphs[hash(x, y, frame/6)%uint32(len(rainGlyphs))])
				fg = trail[d*len(trail)/(tail+1)]
			}
			c.set(x, y, ch, fg, d == 0)
		}
	}
}
