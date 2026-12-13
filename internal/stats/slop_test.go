package stats

import (
	"testing"
	"time"
)

// testConfig pins the thresholds the expectations below were worked out with,
// so tuning DefaultSlopConfig never breaks them.
func testConfig() SlopConfig {
	return SlopConfig{
		WeightIntensity:    30,
		WeightConsistency:  30,
		WeightShortPrompts: 30,
		WeightLateNight:    10,

		FullHoursPerActiveDay: 6,
		FullActiveDayShare:    0.60,
		FullShortPromptShare:  0.40,
		FullLateNightShare:    0.30,
	}
}

func TestDefaultSlopConfig(t *testing.T) {
	c := DefaultSlopConfig()
	if sum := c.WeightIntensity + c.WeightConsistency + c.WeightShortPrompts + c.WeightLateNight; sum != 100 {
		t.Errorf("weights add up to %v, want 100", sum)
	}
	for name, v := range map[string]float64{
		"FullHoursPerActiveDay": c.FullHoursPerActiveDay,
		"FullActiveDayShare":    c.FullActiveDayShare,
		"FullShortPromptShare":  c.FullShortPromptShare,
		"FullLateNightShare":    c.FullLateNightShare,
	} {
		if v <= 0 {
			t.Errorf("%s = %v, must be above 0", name, v)
		}
	}
	for _, share := range []float64{c.FullActiveDayShare, c.FullShortPromptShare, c.FullLateNightShare} {
		if share > 1 {
			t.Errorf("a share threshold is %v, must not exceed 1", share)
		}
	}
}

func TestSlopScore(t *testing.T) {
	cfg := testConfig()
	tests := []struct {
		name   string
		r      Result
		period int
		want   int
	}{
		{"nothing at all", Result{}, 365, 0},
		{"everything maxed", Result{Hours: 600, ActiveDays: 100, Prompts: 100, ShortPrompts: 100, Sessions: 10, LateNightSessions: 10}, 100, 100},
		{"far beyond the full values is clamped", Result{Hours: 5000, ActiveDays: 100, Prompts: 10, ShortPrompts: 10, Sessions: 1, LateNightSessions: 1}, 100, 100},
		// 3 h/day = half of 6 -> 15, 30/100 days = half of 60% -> 15,
		// 20% short = half of 40% -> 15, 15% late = half of 30% -> 5.
		{"everything at half", Result{Hours: 90, ActiveDays: 30, Prompts: 100, ShortPrompts: 20, Sessions: 20, LateNightSessions: 3}, 100, 50},
		{"only consistency", Result{Hours: 0, ActiveDays: 60, Prompts: 0}, 100, 30},
		{"zero period does not divide by zero", Result{Hours: 5, ActiveDays: 5, Prompts: 5, ShortPrompts: 5, Sessions: 1}, 0, 35},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := cfg.Score(tc.r, tc.period)
			if got.Score != tc.want {
				t.Errorf("Score = %d, want %d (%+v)", got.Score, tc.want, got.Components)
			}
			for _, c := range got.Components {
				if c.Fill < 0 || c.Fill > 1 {
					t.Errorf("%s fill %v is outside 0..1", c.Label, c.Fill)
				}
			}
		})
	}
}

func TestSlopScoreIsRounded(t *testing.T) {
	// Only intensity: 1 h/day of 6 -> 30 * (1/6) = 5.0; 0.9 h -> 4.5 rounds to 5.
	cfg := testConfig()
	r := Result{Hours: 0.9, ActiveDays: 1}
	if got := cfg.Score(r, 1_000_000).Score; got != 5 {
		t.Errorf("Score = %d, want 5", got)
	}
}

func TestSlopConfigIsTheOnlyKnob(t *testing.T) {
	cfg := testConfig()
	cfg.WeightIntensity, cfg.WeightConsistency, cfg.WeightShortPrompts, cfg.WeightLateNight = 0, 0, 0, 100
	cfg.FullLateNightShare = 0.5
	r := Result{Sessions: 10, LateNightSessions: 5}
	if got := cfg.Score(r, 365).Score; got != 100 {
		t.Errorf("Score = %d, want 100 with the custom config", got)
	}
}

func TestSlopComponentTexts(t *testing.T) {
	s := testConfig().Score(Result{Hours: 21, ActiveDays: 10, Prompts: 50, ShortPrompts: 19, Sessions: 9, LateNightSessions: 2}, 100)
	want := []string{
		"Hours with AI per active day: 2.1 h",
		"Days you used AI: 10%",
		"Short prompts: 38%",
		"Late-night sessions: 22%",
	}
	if len(s.Components) != len(want) {
		t.Fatalf("components = %d, want %d", len(s.Components), len(want))
	}
	for i, w := range want {
		if s.Components[i].Text != w {
			t.Errorf("component %d text = %q, want %q", i, s.Components[i].Text, w)
		}
	}
}

func TestSlopStrongest(t *testing.T) {
	// Points: intensity 30*0.35=10.5, consistency 30*(0.1/0.6)=5, short 30*0.95=28.5, late 10*0.73=7.3
	s := testConfig().Score(Result{Hours: 21, ActiveDays: 10, Prompts: 50, ShortPrompts: 19, Sessions: 9, LateNightSessions: 2}, 100)
	top := s.Strongest(2)
	if len(top) != 2 || top[0].Label != "Short prompts" || top[1].Label != "Hours with AI per active day" {
		t.Errorf("Strongest(2) = %+v", top)
	}
	if all := s.Strongest(10); len(all) != 4 {
		t.Errorf("Strongest(10) returned %d, want all 4", len(all))
	}
	if none := testConfig().Score(Result{}, 365).Strongest(3); len(none) != 0 {
		t.Errorf("Strongest on an empty recap = %+v, want none", none)
	}
}

func TestTitleFor(t *testing.T) {
	tests := []struct {
		score int
		want  string
	}{
		{0, "Stack Overflow User"},
		{19, "Stack Overflow User"},
		{20, "Side-Prompter"},
		{39, "Side-Prompter"},
		{40, "Average Vibe Coder"},
		{59, "Average Vibe Coder"},
		{60, "Vibeaholic"},
		{79, "Vibeaholic"},
		{80, "Slop King"},
		{100, "Slop King"},
		{-5, "Stack Overflow User"},
		{250, "Slop King"},
	}
	for _, tc := range tests {
		title, desc := TitleFor(tc.score)
		if title != tc.want || desc == "" {
			t.Errorf("TitleFor(%d) = %q (desc %q), want %q", tc.score, title, desc, tc.want)
		}
	}
}

func TestPeriodDays(t *testing.T) {
	now := time.Date(2026, time.December, 13, 15, 0, 0, 0, time.UTC) // day 347
	// days builds a DayPrompts slice with one prompt on each given day index.
	days := func(year int, active ...int) []int {
		d := make([]int, daysInYear(year))
		for _, i := range active {
			d[i] = 1
		}
		return d
	}
	tests := []struct {
		name string
		r    Result
		want int
	}{
		{"past year from Jan 1st", Result{Year: 2025, DayPrompts: days(2025, 0)}, 365},
		{"past leap year from Jan 1st", Result{Year: 2024, DayPrompts: days(2024, 0)}, 366},
		{"past year starting in October", Result{Year: 2025, DayPrompts: days(2025, 274, 300)}, 91},
		{"current year starting in July", Result{Year: 2026, DayPrompts: days(2026, 181)}, 166},
		{"current year, first prompt today", Result{Year: 2026, DayPrompts: days(2026, 346)}, 1},
		{"no prompts: the whole period", Result{Year: 2026, DayPrompts: days(2026)}, 347},
		{"future year with no prompts", Result{Year: 2027, DayPrompts: days(2027)}, 365},
	}
	for _, tc := range tests {
		if got := PeriodDays(tc.r, now); got != tc.want {
			t.Errorf("%s: PeriodDays = %d, want %d", tc.name, got, tc.want)
		}
	}
	if got := PeriodDays(Result{Year: 2026, DayPrompts: days(2026, 0)}, time.Date(2026, time.January, 1, 0, 5, 0, 0, time.UTC)); got != 1 {
		t.Errorf("on Jan 1st PeriodDays = %d, want 1", got)
	}
}
