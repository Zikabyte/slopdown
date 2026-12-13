package stats

import (
	"testing"
	"time"

	"github.com/zikabyte/slopdown/internal/parser"
)

func at(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, time.UTC)
}

func TestSummaryCounts(t *testing.T) {
	s := NewSummary(2026, time.UTC)
	events := []parser.Event{
		{Agent: "claude", SessionID: "s1", Role: parser.RoleUser, Time: at(2026, 3, 1, 10, 0)},
		{Agent: "claude", SessionID: "s1", Role: parser.RoleAssistant, Model: "m-a", Time: at(2026, 3, 1, 10, 1)},
		{Agent: "claude", SessionID: "s1", Role: parser.RoleAssistant, Model: "m-a", Time: at(2026, 3, 1, 10, 2)},
		{Agent: "claude", SessionID: "s2", Role: parser.RoleUser, Time: at(2026, 5, 9, 8, 0)},
		{Agent: "codex", SessionID: "c1", Role: parser.RoleUser, Time: at(2026, 12, 6, 23, 0)},
		{Agent: "codex", SessionID: "c1", Role: parser.RoleAssistant, Model: "m-b", Time: at(2026, 12, 6, 23, 1)},
		{Agent: "codex", SessionID: "c1", Role: parser.RoleAssistant, Time: at(2026, 12, 6, 23, 2)},
	}
	for _, e := range events {
		s.Add(e)
	}

	cl := s.Agent("claude")
	if cl.Prompts != 2 || cl.Assistants != 2 || cl.Sessions() != 2 || cl.Models["m-a"] != 2 {
		t.Errorf("claude = prompts %d assistants %d sessions %d models %v", cl.Prompts, cl.Assistants, cl.Sessions(), cl.Models)
	}
	if !cl.First.Equal(at(2026, 3, 1, 10, 0)) || !cl.Last.Equal(at(2026, 5, 9, 8, 0)) {
		t.Errorf("claude range = %v .. %v", cl.First, cl.Last)
	}
	cx := s.Agent("codex")
	if cx.Prompts != 1 || cx.Assistants != 2 || cx.UnknownModel != 1 || cx.Models["m-b"] != 1 {
		t.Errorf("codex = prompts %d assistants %d unknown %d models %v", cx.Prompts, cx.Assistants, cx.UnknownModel, cx.Models)
	}
	if got := s.TotalPrompts(); got != 3 {
		t.Errorf("total prompts = %d, want 3", got)
	}
	if all := s.AllModels(); all["m-a"] != 2 || all["m-b"] != 1 {
		t.Errorf("all models = %v", all)
	}
}

func TestSummaryYearFilter(t *testing.T) {
	// Asia/Jakarta-like zone: UTC+7, so 20:00 UTC on Dec 31 is already Jan 1 locally.
	plus7 := time.FixedZone("UTC+7", 7*60*60)
	tests := []struct {
		name      string
		year      int
		ev        time.Time
		wantCount int
	}{
		{"inside", 2026, at(2026, 6, 1, 12, 0), 1},
		{"last second of year in zone", 2026, at(2026, 12, 31, 16, 59), 1},
		{"new year already in zone", 2026, at(2026, 12, 31, 17, 0), 0},
		{"new year counts for next year", 2027, at(2026, 12, 31, 17, 0), 1},
		{"earlier year", 2026, at(2025, 6, 1, 12, 0), 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSummary(tc.year, plus7)
			s.Add(parser.Event{Agent: "claude", SessionID: "s", Role: parser.RoleUser, Time: tc.ev})
			a := s.Agent("claude")
			if a.Prompts != tc.wantCount {
				t.Errorf("prompts = %d, want %d", a.Prompts, tc.wantCount)
			}
			if tc.wantCount == 0 && a.OutOfYear != 1 {
				t.Errorf("OutOfYear = %d, want 1", a.OutOfYear)
			}
		})
	}
}

func TestSummaryUndatedAndEmptySession(t *testing.T) {
	s := NewSummary(2026, time.UTC)
	s.Add(parser.Event{Agent: "claude", Role: parser.RoleUser})
	s.Add(parser.Event{Agent: "claude", Role: parser.RoleUser, Time: at(2026, 1, 2, 3, 4)})
	a := s.Agent("claude")
	if a.Undated != 1 || a.Prompts != 1 || a.Sessions() != 0 {
		t.Errorf("undated=%d prompts=%d sessions=%d, want 1, 1, 0", a.Undated, a.Prompts, a.Sessions())
	}
}

func TestSummaryUnknownAgentIsEmptyNotNil(t *testing.T) {
	a := NewSummary(2026, nil).Agent("nobody")
	if a == nil || a.Prompts != 0 || a.Sessions() != 0 || a.Models == nil {
		t.Errorf("unexpected summary for unknown agent: %+v", a)
	}
}

func TestSummaryToolEventsAreNotMessages(t *testing.T) {
	s := NewSummary(2026, time.UTC)
	s.Add(parser.Event{Agent: "codex", SessionID: "c1", Role: parser.RoleTool, Time: at(2026, 5, 5, 5, 5), EditExts: []string{".go"}})
	a := s.Agent("codex")
	if a.Prompts != 0 || a.Assistants != 0 || a.UnknownModel != 0 || len(a.Models) != 0 {
		t.Errorf("a tool call changed message counters: %+v", a)
	}
}
