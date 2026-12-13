package ui

// Block letters for the wordmark, five cells wide and five rows tall, with
// the corners cut so they read softer than a plain grid. Only the letters of
// "SLOPDOWN" exist.
var letterFont = map[rune][digitH]string{
	'S': {" ████", "█    ", " ███ ", "    █", "████ "},
	'L': {"█    ", "█    ", "█    ", "█    ", "█████"},
	'O': {" ███ ", "█   █", "█   █", "█   █", " ███ "},
	'P': {"████ ", "█   █", "████ ", "█    ", "█    "},
	'D': {"████ ", "█   █", "█   █", "█   █", "████ "},
	'W': {"█   █", "█   █", "█ █ █", "█ █ █", " █ █ "},
	'N': {"█   █", "██  █", "█ █ █", "█  ██", "█   █"},
}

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
