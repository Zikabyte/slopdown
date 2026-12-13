package ui

import (
	"testing"

	"github.com/zikabyte/slopdown/internal/stats"
)

// Every language the extension map knows must have a logo that is not empty
// and whose pixels all have a color.
func TestEveryLanguageHasALogo(t *testing.T) {
	for _, lang := range stats.Languages() {
		l := logoFor(lang)
		lit := 0
		for y := range l.px {
			for x := range l.px[y] {
				key := l.px[y][x]
				if key == 0 {
					continue
				}
				lit++
				if l.pal[key] == nil {
					t.Errorf("%s: pixel (%d,%d) uses key %q with no color", lang, x, y, key)
				}
			}
		}
		if lit < 20 {
			t.Errorf("%s: only %d lit pixels, the logo is nearly empty", lang, lit)
		}
	}
}

func TestLogoBuildersAreKnownLanguages(t *testing.T) {
	known := map[string]bool{}
	for _, l := range stats.Languages() {
		known[l] = true
	}
	for name := range logoBuilders {
		if !known[name] {
			t.Errorf("logo for %q, but the extension map has no such language", name)
		}
	}
	for name := range badgeCodes {
		if !known[name] {
			t.Errorf("badge code for %q, but the extension map has no such language", name)
		}
	}
}
