// Package water turns a prompt count into a rough, parody "water wasted"
// number. It is an estimate, never science: the constant is a vendor figure
// for a median chat prompt, and coding-agent prompts are heavier.
package water

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// DefaultMLPerPrompt is a rough guess for one prompt to a coding agent, in
// millilitres. A prompt to an agent triggers many model calls, so it costs far
// more than a chat message (Google's published median for a text prompt is
// only 0.26 mL). Nobody publishes a figure for agents, so this is a round
// number in the range people quote, and users can override it.
const DefaultMLPerPrompt = 5

// Estimate returns the water use in millilitres.
func Estimate(prompts int, mlPerPrompt float64) float64 {
	if prompts <= 0 || mlPerPrompt <= 0 {
		return 0
	}
	return float64(prompts) * mlPerPrompt
}

// Unit is a friendly measure to compare a volume to.
type Unit struct {
	Name   string
	Plural string
	ML     float64
}

// Units is ordered from small to large. Add a line to add a unit.
var Units = []Unit{
	{"glass of water", "glasses of water", 250},
	{"bottle", "bottles", 500},
	{"jerrycan", "jerrycans", 20_000},
	{"kiddie pool", "kiddie pools", 300_000},
}

// Format writes the volume with a tilde, in mL below one litre and in litres
// above: "~127 mL", "~1.3 L", "~5 L".
func Format(ml float64) string {
	if ml < 1000 {
		return "~" + trim(ml, 0) + " mL"
	}
	litres := ml / 1000
	if litres < 10 {
		return "~" + trim(litres, 1) + " L"
	}
	return "~" + trim(litres, 0) + " L"
}

// Comparison describes the volume with the largest unit it fills at least
// once: "about 12 bottles". Below one glass it says so.
func Comparison(ml float64) string {
	first := Units[0]
	if ml < first.ML {
		return "less than a " + first.Name
	}
	unit := first
	for _, u := range Units {
		if ml >= u.ML {
			unit = u
		}
	}
	n := ml / unit.ML
	digits := 0
	if n < 10 {
		digits = 1
	}
	text := trim(n, digits)
	name := unit.Plural
	if text == "1" {
		name = unit.Name
	}
	return fmt.Sprintf("about %s %s", text, name)
}

// trim rounds to the given number of decimals and drops a useless ".0".
func trim(v float64, decimals int) string {
	p := math.Pow(10, float64(decimals))
	s := strconv.FormatFloat(math.Round(v*p)/p, 'f', decimals, 64)
	if decimals > 0 {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}
