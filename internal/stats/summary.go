package stats

import (
	"time"

	"github.com/zikabyte/slopdown/internal/parser"
)

// AgentSummary holds the counters for one agent. Only counts, dates and model
// names live here; message text never does.
type AgentSummary struct {
	Prompts      int
	Assistants   int
	Models       ModelCounts
	UnknownModel int // assistant messages sent before the model was announced
	Dated        int // events in the year that carry a timestamp
	First, Last  time.Time
	Undated      int // events skipped because they have no usable timestamp
	OutOfYear    int // events skipped because they fall outside the year

	sessions map[string]struct{}
}

// Sessions is the number of distinct sessions with at least one event in the year.
func (a *AgentSummary) Sessions() int { return len(a.sessions) }

// Summary collects AgentSummary values for one calendar year.
type Summary struct {
	Year    int
	ByAgent map[string]*AgentSummary

	loc *time.Location
}

// NewSummary starts an empty summary for year. The year is judged in loc, so
// a prompt sent at 00:30 on January 1st local time belongs to the new year.
// A nil loc means the machine's local time zone.
func NewSummary(year int, loc *time.Location) *Summary {
	if loc == nil {
		loc = time.Local
	}
	return &Summary{Year: year, ByAgent: map[string]*AgentSummary{}, loc: loc}
}

// Add counts one event.
func (s *Summary) Add(e parser.Event) {
	a := s.agent(e.Agent)
	if e.Time.IsZero() {
		a.Undated++
		return
	}
	t := e.Time.In(s.loc)
	if t.Year() != s.Year {
		a.OutOfYear++
		return
	}

	a.Dated++
	if a.First.IsZero() || t.Before(a.First) {
		a.First = t
	}
	if t.After(a.Last) {
		a.Last = t
	}
	if e.SessionID != "" {
		a.sessions[e.SessionID] = struct{}{}
	}

	switch e.Role {
	case parser.RoleUser:
		a.Prompts++
	case parser.RoleAssistant:
		a.Assistants++
		if e.Model == "" {
			a.UnknownModel++
		} else {
			a.Models[e.Model]++
		}
	}
}

// Agent returns the summary for one agent. An agent with no events gets an
// empty summary, never nil.
func (s *Summary) Agent(name string) *AgentSummary {
	if a, ok := s.ByAgent[name]; ok {
		return a
	}
	return newAgentSummary()
}

// TotalPrompts adds up prompts across all agents.
func (s *Summary) TotalPrompts() int {
	n := 0
	for _, a := range s.ByAgent {
		n += a.Prompts
	}
	return n
}

// AllModels merges the model counts of every agent.
func (s *Summary) AllModels() ModelCounts {
	all := ModelCounts{}
	for _, a := range s.ByAgent {
		for m, n := range a.Models {
			all[m] += n
		}
	}
	return all
}

func (s *Summary) agent(name string) *AgentSummary {
	a, ok := s.ByAgent[name]
	if !ok {
		a = newAgentSummary()
		s.ByAgent[name] = a
	}
	return a
}

func newAgentSummary() *AgentSummary {
	return &AgentSummary{Models: ModelCounts{}, sessions: map[string]struct{}{}}
}
