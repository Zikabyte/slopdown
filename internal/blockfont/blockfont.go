// Package blockfont holds the block letters and digits of the slideshow, so
// the share card can draw the same SLOPDOWN wordmark and the same score
// digits as the terminal does. Glyphs are five cells wide and five rows tall;
// a "█" is a filled cell.
package blockfont

const (
	W   = 5 // glyph width in cells
	H   = 5 // glyph height in rows
	Gap = 1 // empty cells between two glyphs
)

// Letters are the block letters of the wordmark, with the corners cut so they
// read softer than a plain grid. Only the letters of "SLOPDOWN" exist.
var Letters = map[rune][H]string{
	'S': {" ████", "█    ", " ███ ", "    █", "████ "},
	'L': {"█    ", "█    ", "█    ", "█    ", "█████"},
	'O': {" ███ ", "█   █", "█   █", "█   █", " ███ "},
	'P': {"████ ", "█   █", "████ ", "█    ", "█    "},
	'D': {"████ ", "█   █", "█   █", "█   █", "████ "},
	'W': {"█   █", "█   █", "█ █ █", "█ █ █", " █ █ "},
	'N': {"█   █", "██  █", "█ █ █", "█  ██", "█   █"},
}

// Digits are the block digits 0 to 9.
var Digits = [10][H]string{
	{"█████", "█   █", "█   █", "█   █", "█████"},
	{"  █  ", " ██  ", "  █  ", "  █  ", " ███ "},
	{"█████", "    █", "█████", "█    ", "█████"},
	{"█████", "    █", "█████", "    █", "█████"},
	{"█   █", "█   █", "█████", "    █", "    █"},
	{"█████", "█    ", "█████", "    █", "█████"},
	{"█████", "█    ", "█████", "█   █", "█████"},
	{"█████", "    █", "   █ ", "  █  ", "  █  "},
	{"█████", "█   █", "█████", "█   █", "█████"},
	{"█████", "█   █", "█████", "    █", "█████"},
}
