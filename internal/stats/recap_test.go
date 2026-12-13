package stats

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/zikabyte/slopdown/internal/parser"
)

// Every test names its zone, so results do not depend on the machine's own
// time zone (CI runners are UTC, developers are not).
var jakarta = time.FixedZone("UTC+7", 7*60*60)

func ev(role parser.Role, session string, ts time.Time) parser.Event {
	return parser.Event{Agent: "claude", SessionID: session, Role: role, Time: ts}
}

func local(day, hour, min int) time.Time {
	return time.Date(2026, time.March, day, hour, min, 0, 0, jakarta)
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestRecapHours(t *testing.T) {
	r := NewRecap(2026, jakarta)
	// One session: 5 min, then a 25 min gap that is capped to 10 min.
	// Events arrive out of order on purpose.
	r.Add(ev(parser.RoleUser, "s1", local(1, 10, 30)))
	r.Add(ev(parser.RoleUser, "s1", local(1, 10, 0)))
	r.Add(ev(parser.RoleAssistant, "s1", local(1, 10, 5)))
	// A second session in another agent with the same id counts separately.
	other := ev(parser.RoleUser, "s1", local(2, 9, 0))
	other.Agent = "codex"
	r.Add(other)
	r.Add(parser.Event{Agent: "codex", SessionID: "s1", Role: parser.RoleAssistant, Time: local(2, 9, 3)})

	got := r.Result().Hours
	want := (5.0 + 10.0 + 3.0) / 60
	if !near(got, want) {
		t.Errorf("Hours = %v, want %v", got, want)
	}
}

func TestRecapHoursSingleEventIsZero(t *testing.T) {
	r := NewRecap(2026, jakarta)
	r.Add(ev(parser.RoleUser, "s1", local(1, 10, 0)))
	if got := r.Result().Hours; got != 0 {
		t.Errorf("Hours = %v, want 0", got)
	}
}

func TestRecapIgnoresUndatedAndOtherYears(t *testing.T) {
	r := NewRecap(2026, jakarta)
	r.Add(parser.Event{Agent: "claude", SessionID: "s", Role: parser.RoleUser})
	r.Add(ev(parser.RoleUser, "s", time.Date(2025, 12, 31, 12, 0, 0, 0, jakarta)))
	// 20:00 UTC on Dec 31 is already Jan 1 in UTC+7, so it belongs to 2027.
	r.Add(ev(parser.RoleUser, "s", time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC)))
	res := r.Result()
	if res.Prompts != 0 || res.ActiveDays != 0 || res.Sessions != 0 {
		t.Errorf("expected nothing counted, got %+v", res)
	}
}

func TestRecapDaysAndStreak(t *testing.T) {
	r := NewRecap(2026, jakarta)
	// Mar 1,2,3 in a row (3 days), gap on the 4th, then Mar 5,6 (2 days).
	for _, d := range []int{1, 2, 2, 3, 5, 6} {
		r.Add(ev(parser.RoleUser, "s", local(d, 12, 0)))
	}
	res := r.Result()
	if res.Prompts != 6 || res.ActiveDays != 5 || res.LongestStreak != 3 {
		t.Errorf("prompts=%d activeDays=%d streak=%d, want 6, 5, 3", res.Prompts, res.ActiveDays, res.LongestStreak)
	}
	if len(res.DayPrompts) != 365 {
		t.Errorf("DayPrompts length = %d, want 365", len(res.DayPrompts))
	}
	// March 1st is day 60 of a non-leap year, so index 59.
	if res.DayPrompts[59] != 1 || res.DayPrompts[60] != 2 {
		t.Errorf("DayPrompts[59..60] = %d, %d, want 1, 2", res.DayPrompts[59], res.DayPrompts[60])
	}
}

func TestRecapLeapYearHas366Days(t *testing.T) {
	if got := len(NewRecap(2024, time.UTC).Result().DayPrompts); got != 366 {
		t.Errorf("2024 DayPrompts length = %d, want 366", got)
	}
}

func TestRecapDaysUseTheLocalZone(t *testing.T) {
	// 18:30 UTC on Mar 1 is 01:30 on Mar 2 in UTC+7.
	r := NewRecap(2026, jakarta)
	r.Add(ev(parser.RoleUser, "s", time.Date(2026, 3, 1, 18, 30, 0, 0, time.UTC)))
	res := r.Result()
	if res.DayPrompts[60] != 1 || res.DayPrompts[59] != 0 {
		t.Errorf("prompt landed on the wrong day: %v %v", res.DayPrompts[59], res.DayPrompts[60])
	}
	if res.LateNightSessions != 1 {
		t.Errorf("LateNightSessions = %d, want 1 (01:30 local)", res.LateNightSessions)
	}
}

func TestRecapLateNightSessions(t *testing.T) {
	tests := []struct {
		name     string
		start    time.Time
		prompt   bool
		wantLate int
		wantAll  int
	}{
		{"00:00 is late night", local(1, 0, 0), true, 1, 1},
		{"04:59 is late night", local(1, 4, 59), true, 1, 1},
		{"05:00 is not", local(1, 5, 0), true, 0, 1},
		{"noon is not", local(1, 12, 0), true, 0, 1},
		{"no prompt, not a session", local(1, 2, 0), false, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRecap(2026, jakarta)
			role := parser.RoleAssistant
			if tc.prompt {
				role = parser.RoleUser
			}
			r.Add(ev(role, "s", tc.start))
			res := r.Result()
			if res.LateNightSessions != tc.wantLate || res.Sessions != tc.wantAll {
				t.Errorf("late=%d sessions=%d, want %d and %d", res.LateNightSessions, res.Sessions, tc.wantLate, tc.wantAll)
			}
		})
	}
}

func TestRecapSessionStartsAtItsFirstEvent(t *testing.T) {
	// The session begins at 04:00 (late night) even though the prompt came later
	// and the first event arrives last.
	r := NewRecap(2026, jakarta)
	r.Add(ev(parser.RoleUser, "s", local(1, 9, 0)))
	r.Add(ev(parser.RoleAssistant, "s", local(1, 4, 0)))
	if got := r.Result().LateNightSessions; got != 1 {
		t.Errorf("LateNightSessions = %d, want 1", got)
	}
}

func TestRecapBusiestHour(t *testing.T) {
	r := NewRecap(2026, jakarta)
	if got := r.Result().BusiestHour; got != -1 {
		t.Errorf("BusiestHour with no prompts = %d, want -1", got)
	}
	for _, h := range []int{22, 23, 23, 9, 9, 22} {
		r.Add(ev(parser.RoleUser, "s", local(1, h, 0)))
	}
	// 9, 22 and 23: 9 has two prompts, 22 has two, 23 has two. Earliest wins.
	if got := r.Result().BusiestHour; got != 9 {
		t.Errorf("BusiestHour = %d, want 9 (ties go to the earliest hour)", got)
	}
	r.Add(ev(parser.RoleUser, "s", local(2, 23, 0)))
	if got := r.Result().BusiestHour; got != 23 {
		t.Errorf("BusiestHour = %d, want 23", got)
	}
}

func TestRecapModelsAndLanguages(t *testing.T) {
	r := NewRecap(2026, jakarta)
	add := func(role parser.Role, model string, exts ...string) {
		e := ev(role, "s", local(1, 12, 0))
		e.Model, e.EditExts = model, exts
		r.Add(e)
	}
	add(parser.RoleAssistant, "model-a", ".dart", ".dart", ".md")
	add(parser.RoleAssistant, "model-a", ".py")
	add(parser.RoleAssistant, "model-b")
	add(parser.RoleAssistant, "") // model not announced
	add(parser.RoleTool, "", ".dart", ".json")

	res := r.Result()
	if res.FavoriteModel != "model-a" || !near(res.ModelShare, 2.0/3) {
		t.Errorf("favorite = %q %v, want model-a 2/3", res.FavoriteModel, res.ModelShare)
	}
	if len(res.TopModels) != 2 || res.TopModels[0].Name != "model-a" || res.TopModels[1].Name != "model-b" {
		t.Errorf("TopModels = %v, want model-a then model-b", res.TopModels)
	}
	if res.Assistants != 4 {
		t.Errorf("Assistants = %d, want 4 (a tool call is not a message)", res.Assistants)
	}
	// Edits: dart x3, python x1; markdown and json are not programming languages.
	if res.TopLanguage != "Dart" || !near(res.LanguageShare, 0.75) || res.LanguageEdits != 4 {
		t.Errorf("language = %q %v over %d edits, want Dart 0.75 over 4", res.TopLanguage, res.LanguageShare, res.LanguageEdits)
	}
	if len(res.TopLanguages) != 2 || res.TopLanguages[0].Name != "Dart" || res.TopLanguages[1].Name != "Python" {
		t.Errorf("TopLanguages = %v, want Dart then Python", res.TopLanguages)
	}
}

func TestRecapResultCanBeCalledTwice(t *testing.T) {
	r := NewRecap(2026, jakarta)
	r.Add(ev(parser.RoleUser, "s", local(1, 10, 0)))
	r.Add(ev(parser.RoleUser, "s", local(1, 10, 4)))
	a, b := r.Result(), r.Result()
	if !near(a.Hours, b.Hours) || a.Hours == 0 {
		t.Errorf("hours differ between calls: %v vs %v", a.Hours, b.Hours)
	}
}

func TestRecapTextCounters(t *testing.T) {
	r := NewRecap(2026, jakarta)
	user := func(text string) {
		e := ev(parser.RoleUser, "s", local(1, 12, 0))
		e.Text = text
		r.Add(e)
	}
	assistant := func(text string) {
		e := ev(parser.RoleAssistant, "s", local(1, 12, 1))
		e.Model, e.Text = "model-a", text
		r.Add(e)
	}
	user("fix it")                        // short
	user("thanks, now fix the login")     // thanks
	user("WHY IS THIS STILL BROKEN")      // caps
	user("makasih! tolong fix the bug")   // thanks
	user("")                              // short (image only)
	assistant("Sorry, sorry, my mistake") // one apologizing message
	assistant("Done.")
	assistant("I apologize for that.")

	res := r.Result()
	if res.Prompts != 5 || res.ShortPrompts != 2 || res.Thanks != 2 || res.AllCaps != 1 {
		t.Errorf("prompts=%d short=%d thanks=%d caps=%d, want 5, 2, 2, 1", res.Prompts, res.ShortPrompts, res.Thanks, res.AllCaps)
	}
	if res.Apologies != 2 {
		t.Errorf("Apologies = %d, want 2 (messages, not occurrences)", res.Apologies)
	}
	// fix x3, then a tie at one use each, broken alphabetically: broken, bug.
	want := []WordCount{{"fix", 3}, {"broken", 1}, {"bug", 1}}
	if !reflect.DeepEqual(res.TopWords, want) {
		t.Errorf("TopWords = %v, want %v", res.TopWords, want)
	}
}

func TestRecapTextOfOtherRolesIsIgnored(t *testing.T) {
	r := NewRecap(2026, jakarta)
	a := ev(parser.RoleAssistant, "s", local(1, 12, 0))
	a.Model, a.Text = "m", "thanks THANKS thanks"
	r.Add(a)
	tool := ev(parser.RoleTool, "s", local(1, 12, 1))
	tool.Text = "sorry"
	r.Add(tool)
	res := r.Result()
	if res.Thanks != 0 || res.Apologies != 0 || len(res.TopWords) != 0 {
		t.Errorf("text of non-user events leaked into prompt counters: %+v", res)
	}
}
