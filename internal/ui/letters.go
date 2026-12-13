package ui

import "github.com/zikabyte/slopdown/internal/blockfont"

// letterFont is the wordmark font, shared with the share card.
var letterFont = blockfont.Letters

// wordRows draws word in block letters as plain text rows.
func wordRows(word string) [digitH]string {
	var rows [digitH]string
	for i, ch := range word {
		glyph := letterFont[ch]
		for r := range rows {
			if i > 0 {
				rows[r] += spaces(digitGap)
			}
			rows[r] += glyph[r]
		}
	}
	return rows
}
