package ui

import "strings"

// Block digits, five cells wide and five rows tall.
var digitFont = [10][5]string{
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

const (
	digitW   = 5
	digitH   = 5
	digitGap = 1
)

// digitRows renders n as five rows of block digits, right-aligned in a field
// of the given number of digits so the picture does not jump while counting.
// Each row is plain text; callers color it.
func digitRows(n, field int) [digitH]string {
	s := itoa(n)
	for len(s) < field {
		s = " " + s
	}
	var rows [digitH]string
	for r := 0; r < digitH; r++ {
		var b strings.Builder
		for i, ch := range s {
			if i > 0 {
				b.WriteString(spaces(digitGap))
			}
			if ch == ' ' {
				b.WriteString(spaces(digitW))
				continue
			}
			b.WriteString(digitFont[ch-'0'][r])
		}
		rows[r] = b.String()
	}
	return rows
}

func itoa(n int) string {
	if n <= 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// bigRows renders text made of digits, dots and spaces as five rows of block
// characters. A space is as wide as a digit, so a number can be padded to a
// fixed width while it counts up.
func bigRows(s string) [digitH]string {
	var rows [digitH]string
	for i, ch := range s {
		for r := 0; r < digitH; r++ {
			if i > 0 {
				rows[r] += spaces(digitGap)
			}
			switch {
			case ch >= '0' && ch <= '9':
				rows[r] += digitFont[ch-'0'][r]
			case ch == '.':
				if r == digitH-1 {
					rows[r] += "██"
				} else {
					rows[r] += "  "
				}
			default:
				rows[r] += spaces(digitW)
			}
		}
	}
	return rows
}
