package stats

import (
	"sort"
	"time"

	"github.com/zikabyte/slopdown/internal/parser"
)

// maxGap caps the time counted between two events of one session, so a
// session left open overnight does not inflate "hours spent".
const maxGap = 10 * time.Minute

// Recap collects everything the slides show. Feed it every Event with Add,
// then read the numbers with Result. It holds counters and timestamps only;
// the one word it tracks stays inside WordCounter.
type Recap struct {
	year int
	loc  *time.Location

	sessions map[string]*session

	dayPrompts  []int // one per day of the year, index = day of year - 1
	hourPrompts [24]int
	prompts     int

	assistants int
	models     ModelCounts
	languages  LanguageCounts
}

type session struct {
	times     []time.Time
	hasPrompt bool
}

// NewRecap starts an empty recap for one calendar year. Days and hours are
// judged in loc (nil means the machine's local time zone).
func NewRecap(year int, loc *time.Location) *Recap {
	if loc == nil {
		loc = time.Local
	}
	return &Recap{
		year:       year,
		loc:        loc,
		sessions:   map[string]*session{},
		dayPrompts: make([]int, daysInYear(year)),
		models:     ModelCounts{},
		languages:  LanguageCounts{},
	}
}

// Add counts one event. Events with no timestamp or outside the year are ignored.
func (r *Recap) Add(e parser.Event) {
	if e.Time.IsZero() {
		return
	}
	t := e.Time.In(r.loc)
	if t.Year() != r.year {
		return
	}

	key := e.Agent + "\x00" + e.SessionID
	s := r.sessions[key]
	if s == nil {
		s = &session{}
		r.sessions[key] = s
	}
	s.times = append(s.times, t)

	for _, ext := range e.EditExts {
		if lang := LanguageOf(ext); lang != "" {
			r.languages[lang]++
		}
	}

	switch e.Role {
	case parser.RoleUser:
		s.hasPrompt = true
		r.prompts++
		r.dayPrompts[t.YearDay()-1]++
		r.hourPrompts[t.Hour()]++
	case parser.RoleAssistant:
		r.assistants++
		if e.Model != "" {
			r.models[e.Model]++
		}
	}
}

// Result is the finished recap for the year.
type Result struct {
	Year int

	// Slide 1: hours spent with AI.
	Hours float64

	// Slide 2: activity. DayPrompts has one entry per day of the year.
	DayPrompts []int
	Prompts    int
	ActiveDays int // days with at least one prompt

	// Slide 3: favorite model.
	FavoriteModel string
	ModelShare    float64
	Assistants    int

	// Slide 4: top programming language.
	TopLanguage   string
	LanguageShare float64
	LanguageEdits int

	// Slide 7: late-night sessions. A session is one that has at least one
	// prompt; it starts at its first event.
	Sessions          int
	LateNightSessions int // sessions starting between 00:00 and 04:59
	HourPrompts       [24]int
	BusiestHour       int // hour with the most prompts, -1 when there are none

	// Slide 8: the longest run of days in a row with at least one prompt.
	LongestStreak int
}

// Result computes the numbers. It can be called more than once.
func (r *Recap) Result() Result {
	res := Result{
		Year:        r.year,
		DayPrompts:  append([]int(nil), r.dayPrompts...),
		Prompts:     r.prompts,
		Assistants:  r.assistants,
		HourPrompts: r.hourPrompts,
		BusiestHour: -1,
	}

	var total time.Duration
	for _, s := range r.sessions {
		// Sort here instead of trusting arrival order: files are parsed in
		// parallel and a session may be spread over several of them.
		sort.Slice(s.times, func(i, j int) bool { return s.times[i].Before(s.times[j]) })
		for i := 1; i < len(s.times); i++ {
			gap := s.times[i].Sub(s.times[i-1])
			if gap > maxGap {
				gap = maxGap
			}
			total += gap
		}
		if s.hasPrompt {
			res.Sessions++
			if s.times[0].Hour() < 5 {
				res.LateNightSessions++
			}
		}
	}
	res.Hours = total.Hours()

	run := 0
	for _, n := range r.dayPrompts {
		if n > 0 {
			res.ActiveDays++
			run++
			if run > res.LongestStreak {
				res.LongestStreak = run
			}
		} else {
			run = 0
		}
	}

	best := 0
	for hour, n := range r.hourPrompts {
		if n > best {
			best, res.BusiestHour = n, hour
		}
	}

	res.FavoriteModel, res.ModelShare = FavoriteModel(r.models)
	res.TopLanguage, res.LanguageShare = TopLanguage(r.languages)
	for _, n := range r.languages {
		res.LanguageEdits += n
	}
	return res
}

func daysInYear(year int) int {
	return time.Date(year, time.December, 31, 12, 0, 0, 0, time.UTC).YearDay()
}
