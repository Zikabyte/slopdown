package logos

import (
	"image/color"
	"strconv"
)

// Language colors follow the usual GitHub palette, nudged lighter where the
// original is too dark to read on a dark slide. Add a line to give a new
// language its color; anything missing gets the fallback green.
var langColors = map[string]string{
	"Go": "#00ADD8", "Python": "#4B8BBE", "JavaScript": "#F1E05A", "TypeScript": "#3178C6",
	"Jupyter Notebook": "#F37626", "Vue": "#41B883", "Svelte": "#FF3E00",
	"HTML": "#E34C26", "CSS": "#8A63D2", "Dart": "#00B4AB", "Rust": "#DEA584",
	"Java": "#B07219", "Kotlin": "#A97BFF", "Swift": "#F05138", "C": "#5C8DBC",
	"C++": "#F34B7D", "C#": "#9B4F96", "Objective-C": "#438EFF", "Ruby": "#CC342D",
	"PHP": "#8892BF", "Lua": "#6C7BDC", "Perl": "#0298C3", "R": "#198CE7",
	"Julia": "#A270BA", "Zig": "#EC915C", "Nim": "#FFC200", "Solidity": "#AA6746",
	"Scala": "#C22D40", "Elixir": "#9B6FC5", "Erlang": "#B83998", "Haskell": "#8F7FD6",
	"Clojure": "#DB5855", "Shell": "#89E051", "PowerShell": "#5391FE", "SQL": "#E38C00",
}

// Color is the color of a language, or the fallback green for an unknown one.
func Color(lang string) color.Color {
	if c, ok := langColors[lang]; ok {
		return hex(c)
	}
	return hex("#39D353")
}

// hex parses "#RRGGBB". The tables in this package are fixed, so a bad value
// is a typo caught by the tests and falls back to black.
func hex(s string) color.Color {
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil || len(s) != 7 {
		return color.NRGBA{A: 255}
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}
}
