//go:build ignore

// gen_logo writes docs/logo.svg: the SLOPDOWN wordmark of the welcome slide
// (block letters, green gradient, dark shadow) on a transparent background.
//
//	go run docs/gen_logo.go
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/zikabyte/slopdown/internal/blockfont"
)

const (
	cellW = 8  // a cell is one terminal column wide...
	cellH = 16 // ...and two rows tall, like in the slideshow
)

// Top and bottom of the green gradient. They are a little deeper than the
// terminal's so the wordmark also reads on a white page.
var top, bottom = [3]int{0x7B, 0xFF, 0x9A}, [3]int{0x00, 0xB8, 0x2B}

const shadow = "#0B5A22"

func rowColor(r int) string {
	t := float64(r) / float64(blockfont.H-1)
	c := func(i int) int { return int(float64(top[i]) + (float64(bottom[i])-float64(top[i]))*t + 0.5) }
	return fmt.Sprintf("#%02X%02X%02X", c(0), c(1), c(2))
}

func main() {
	var rows [blockfont.H][]rune
	for i, ch := range "SLOPDOWN" {
		for r := range rows {
			if i > 0 {
				rows[r] = append(rows[r], []rune(strings.Repeat(" ", blockfont.Gap))...)
			}
			rows[r] = append(rows[r], []rune(blockfont.Letters[ch][r])...)
		}
	}
	filled := func(r, c int) bool {
		return r >= 0 && r < blockfont.H && c >= 0 && c < len(rows[r]) && rows[r][c] != ' '
	}

	cols := len(rows[0]) + 1 // one more column for the shadow
	w, h := cols*cellW, (blockfont.H+1)*cellH
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %d %d\" width=\"%d\" height=\"%d\" role=\"img\" aria-label=\"slopdown\" shape-rendering=\"crispEdges\">\n", w, h, w, h)
	b.WriteString("  <title>slopdown</title>\n")

	// run draws one rectangle per run of cells in a row, to keep the file small.
	run := func(r int, fill string, in func(c int) bool) {
		for c := 0; c < cols; c++ {
			if !in(c) {
				continue
			}
			start := c
			for c+1 < cols && in(c+1) {
				c++
			}
			fmt.Fprintf(&b, "  <rect x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\" fill=\"%s\"/>\n", start*cellW, r*cellH, (c-start+1)*cellW, cellH, fill)
		}
	}
	// The shadow goes first so the letters sit on top of it.
	b.WriteString("  <g>\n")
	for r := 0; r <= blockfont.H; r++ {
		run(r, shadow, func(c int) bool { return !filled(r, c) && filled(r-1, c-1) })
	}
	b.WriteString("  </g>\n  <g>\n")
	for r := 0; r < blockfont.H; r++ {
		run(r, rowColor(r), func(c int) bool { return filled(r, c) })
	}
	b.WriteString("  </g>\n</svg>\n")

	if err := os.WriteFile("docs/logo.svg", []byte(b.String()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
