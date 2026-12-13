package demo

import (
	"reflect"
	"testing"
	"time"

	"github.com/zikabyte/slopdown/internal/stats"
)

func TestResultIsConsistent(t *testing.T) {
	for _, year := range []int{2024, 2025, 2026} {
		r := Result(year)

		days := time.Date(year, time.December, 31, 12, 0, 0, 0, time.UTC).YearDay()
		if len(r.DayPrompts) != days {
			t.Errorf("%d: DayPrompts has %d entries, want %d", year, len(r.DayPrompts), days)
		}

		sum, active, streak, run := 0, 0, 0, 0
		for _, n := range r.DayPrompts {
			sum += n
			if n > 0 {
				active++
				run++
				streak = max(streak, run)
			} else {
				run = 0
			}
		}
		if sum != r.Prompts || active != r.ActiveDays || streak != r.LongestStreak {
			t.Errorf("%d: prompts/active/streak = %d/%d/%d, want %d/%d/%d", year, r.Prompts, r.ActiveDays, r.LongestStreak, sum, active, streak)
		}

		hours, busiest, best := 0, -1, 0
		for h, n := range r.HourPrompts {
			hours += n
			if n > best {
				best, busiest = n, h
			}
		}
		if hours != r.Prompts || busiest != r.BusiestHour {
			t.Errorf("%d: hourly prompts %d and busiest hour %d, want %d and %d", year, hours, r.BusiestHour, r.Prompts, busiest)
		}

		if len(r.TopModels) != 3 || r.TopModels[0].Name != r.FavoriteModel || r.TopModels[0].Share != r.ModelShare {
			t.Errorf("%d: the demo podium does not match the favorite model: %+v", year, r.TopModels)
		}
		if len(r.TopLanguages) != 3 || r.TopLanguages[0].Name != r.TopLanguage || r.TopLanguages[0].Share != r.LanguageShare {
			t.Errorf("%d: the demo languages do not match the top language: %+v", year, r.TopLanguages)
		}
		if len(r.TopWords) != 3 || r.FavoriteModel == "" || r.TopLanguage == "" {
			t.Errorf("%d: the demo is missing words, model or language: %+v", year, r)
		}
	}
}

func TestResultIsDeterministic(t *testing.T) {
	if !reflect.DeepEqual(Result(2026), Result(2026)) {
		t.Error("two calls for the same year differ")
	}
	if reflect.DeepEqual(Result(2025).DayPrompts, Result(2026).DayPrompts) {
		t.Error("different years should look different")
	}
}

// The demo is what people see first, so it should earn a fun title, not an
// edge one.
func TestResultScoresAsAVibeaholic(t *testing.T) {
	r := Result(2026)
	slop := stats.DefaultSlopConfig().Score(r, stats.PeriodDays(r, time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC)))
	if slop.Score < 60 || slop.Score > 79 {
		t.Errorf("demo score = %d (%s), want a Vibeaholic between 60 and 79: %+v", slop.Score, slop.Title, slop.Components)
	}
}
