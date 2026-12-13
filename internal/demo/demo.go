// Package demo builds a made-up recap for --demo, screenshots and tests.
// Nothing in it comes from real logs: every number is generated.
package demo

import (
	"math/rand/v2"
	"time"

	"github.com/zikabyte/slopdown/internal/stats"
)

// Result returns a recap for year. The same year always gives the same
// numbers, so tests and README screenshots stay stable. The year is filled up
// to early December, like a real recap taken near the end of a year.
func Result(year int) stats.Result {
	rng := rand.New(rand.NewPCG(7, uint64(year)))

	days := time.Date(year, time.December, 31, 12, 0, 0, 0, time.UTC).YearDay()
	filled := min(days, 340)
	jan1 := time.Date(year, time.January, 1, 12, 0, 0, 0, time.UTC).Weekday()

	r := stats.Result{
		Year:        year,
		DayPrompts:  make([]int, days),
		BusiestHour: -1,
	}

	// Heavier on weekdays, lighter on weekends, with a few quiet weeks.
	for i := 0; i < filled; i++ {
		weekend := (int(jan1)+i)%7 == 0 || (int(jan1)+i)%7 == 6
		chance, most := 0.42, 26
		if weekend {
			chance, most = 0.15, 9
		}
		if (i/7)%11 == 6 { // a holiday every few months
			chance = 0.03
		}
		if rng.Float64() < chance {
			r.DayPrompts[i] = 1 + rng.IntN(most)
		}
	}

	run := 0
	for _, n := range r.DayPrompts {
		r.Prompts += n
		if n > 0 {
			r.ActiveDays++
			run++
			r.LongestStreak = max(r.LongestStreak, run)
		} else {
			run = 0
		}
	}

	r.Hours = float64(r.ActiveDays) * 2.4
	r.Assistants = r.Prompts * 10
	r.ShortPrompts = r.Prompts * 14 / 100

	r.FavoriteModel, r.ModelShare = "claude-opus-5-5", 0.62
	r.TopModels = []stats.ModelShare{
		{Name: "claude-opus-5-5", Share: 0.62},
		{Name: "claude-sonnet-5-5", Share: 0.27},
		{Name: "gpt-5.5-codex", Share: 0.11},
	}
	r.TopLanguage, r.LanguageShare, r.LanguageEdits = "TypeScript", 0.46, 1300
	r.TopLanguages = []stats.LanguageShare{
		{Name: "TypeScript", Share: 0.46},
		{Name: "Go", Share: 0.31},
		{Name: "Python", Share: 0.14},
	}
	r.TopWords = []stats.WordCount{{Word: "please", Count: 312}, {Word: "refactor", Count: 187}, {Word: "tests", Count: 141}}

	r.Sessions = r.ActiveDays * 8 / 5
	r.LateNightSessions = r.Sessions * 12 / 100
	r.HourPrompts = spreadOverHours(r.Prompts)
	best := 0
	for h, n := range r.HourPrompts {
		if n > best {
			best, r.BusiestHour = n, h
		}
	}

	r.Apologies, r.Thanks, r.AllCaps = 64, 7, 4
	return r
}

// hourWeights shapes a day: a late-morning peak, an evening peak, and a few
// brave souls after midnight.
var hourWeights = [24]int{
	3, 2, 2, 1, 1, 0, 0, 1, 3, 6, 9, 9,
	6, 5, 7, 8, 8, 6, 5, 6, 8, 11, 12, 7,
}

// spreadOverHours splits total across the day by hourWeights, giving the
// rounding leftovers to the busiest hour so the parts add up exactly.
func spreadOverHours(total int) [24]int {
	var out [24]int
	sum, busiest := 0, 0
	for _, w := range hourWeights {
		sum += w
	}
	left := total
	for h, w := range hourWeights {
		out[h] = total * w / sum
		left -= out[h]
		if w > hourWeights[busiest] {
			busiest = h
		}
	}
	out[busiest] += left
	return out
}
