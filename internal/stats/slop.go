package stats

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// SlopConfig holds every weight and threshold of the Slop Index in one
// place, so tuning it never means hunting through the code. The "full"
// values are first guesses (AGENTS.md 4.2) to be tuned against real logs.
type SlopConfig struct {
	// Weights add up to 100, so the score is a number from 0 to 100.
	WeightIntensity    float64
	WeightConsistency  float64
	WeightShortPrompts float64
	WeightLateNight    float64

	// A component counts as 1.0 at this value or more.
	FullHoursPerActiveDay float64 // average hours with AI on a day you used it
	FullActiveDayShare    float64 // active days / days in the period
	FullShortPromptShare  float64 // prompts shorter than four words
	FullLateNightShare    float64 // sessions starting 00:00-04:59
}

// DefaultSlopConfig returns the owner's weights and the tuned thresholds. They
// were first guessed too high (6 h, 60%, 40%, 30%): a heavy user scored as a
// light one, so each "full" value now describes a really heavy user instead of
// an extreme one.
func DefaultSlopConfig() SlopConfig {
	return SlopConfig{
		WeightIntensity:    30,
		WeightConsistency:  30,
		WeightShortPrompts: 30,
		WeightLateNight:    10,

		FullHoursPerActiveDay: 4,
		FullActiveDayShare:    0.35,
		FullShortPromptShare:  0.20,
		FullLateNightShare:    0.20,
	}
}

// Component is one of the four ingredients of the score.
type Component struct {
	Label  string  // plain words, e.g. "Late-night sessions"
	Text   string  // label and value, e.g. "Late-night sessions: 22%"
	Raw    float64 // the measured value (hours, or a share from 0 to 1)
	Fill   float64 // Raw divided by its full value, clamped to 0..1
	Weight float64
	Points float64 // Fill * Weight: what it adds to the score
}

// Slop is the finished parody score.
type Slop struct {
	Score       int // 0 to 100
	Title       string
	Description string
	// Components are in a fixed order: intensity, consistency, short
	// prompts, late night.
	Components []Component
}

// PeriodDays is the number of days the Consistency component divides by:
// the days from your first prompt of the year until the end of the period
// (the end of a past year, or today for the current one). Counting from the
// first prompt keeps a late starter from being scored as inconsistent for
// months when no log existed yet. now must already be in the user's time zone.
func PeriodDays(r Result, now time.Time) int {
	end := daysInYear(r.Year)
	if r.Year == now.Year() {
		end = now.YearDay()
	}
	first := 0
	for i, n := range r.DayPrompts {
		if n > 0 {
			first = i
			break
		}
	}
	if days := end - first; days > 1 {
		return days
	}
	return 1
}

// Score computes the Slop Index from a finished Result. periodDays comes
// from PeriodDays. The score is a joke, never science.
func (c SlopConfig) Score(r Result, periodDays int) Slop {
	hoursPerDay := ratio(r.Hours, float64(r.ActiveDays))
	activeShare := ratio(float64(r.ActiveDays), float64(periodDays))
	shortShare := ratio(float64(r.ShortPrompts), float64(r.Prompts))
	lateShare := ratio(float64(r.LateNightSessions), float64(r.Sessions))

	comps := []Component{
		component("Hours with AI per active day", fmt.Sprintf("%.1f h", hoursPerDay), hoursPerDay, c.FullHoursPerActiveDay, c.WeightIntensity),
		component("Days you used AI", percent(activeShare), activeShare, c.FullActiveDayShare, c.WeightConsistency),
		component("Short prompts", percent(shortShare), shortShare, c.FullShortPromptShare, c.WeightShortPrompts),
		component("Late-night sessions", percent(lateShare), lateShare, c.FullLateNightShare, c.WeightLateNight),
	}

	var total float64
	for _, comp := range comps {
		total += comp.Points
	}
	score := int(math.Round(total))
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	title, desc := TitleFor(score)
	return Slop{Score: score, Title: title, Description: desc, Components: comps}
}

// Strongest returns up to n components that add the most to the score, the
// biggest first. Components that add nothing are left out.
func (s Slop) Strongest(n int) []Component {
	sorted := append([]Component(nil), s.Components...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Points > sorted[j].Points })
	var out []Component
	for _, comp := range sorted {
		if comp.Points <= 0 || len(out) == n {
			break
		}
		out = append(out, comp)
	}
	return out
}

// titles are chosen by the owner. Each band is [From, next From), and the
// last band includes 100. [CALL] the spec lists overlapping bands (0-20,
// 20-40, ...); a score of exactly 20 therefore lands in the higher band.
var titles = []struct {
	From        int
	Title       string
	Description string
}{
	{0, "Stack Overflow User", "You learned the hard way, you are going to take AI's job."},
	{20, "Side-Prompter", "The AI is on the side. You are still the main character."},
	{40, "Average Vibe Coder", "You and the AI build things together, mostly by feel."},
	{60, "Vibeaholic", `You open the AI before you open the file. Just one more "make no mistakes" should do the trick.`},
	{80, "Slop King", "You haven't typed a for loop in years. Your kingdom runs on tokens and a dream."},
}

// TitleFor returns the title and one-line description for a score.
func TitleFor(score int) (title, description string) {
	best := titles[0]
	for _, t := range titles {
		if score >= t.From {
			best = t
		}
	}
	return best.Title, best.Description
}

func component(label, value string, raw, full, weight float64) Component {
	fill := 0.0
	if full > 0 {
		fill = raw / full
	}
	fill = math.Max(0, math.Min(1, fill))
	return Component{
		Label:  label,
		Text:   label + ": " + value,
		Raw:    raw,
		Fill:   fill,
		Weight: weight,
		Points: fill * weight,
	}
}

// ratio divides without ever producing NaN or Inf.
func ratio(a, b float64) float64 {
	if b <= 0 {
		return 0
	}
	return a / b
}

func percent(share float64) string {
	return fmt.Sprintf("%.0f%%", share*100)
}
