package parser

import (
	"os"
	"strings"
	"testing"
	"time"
)

func parseString(t *testing.T, input string) ([]Event, int) {
	t.Helper()
	var events []Event
	skipped, err := ParseClaude(strings.NewReader(input), func(e Event) { events = append(events, e) })
	if err != nil {
		t.Fatalf("ParseClaude: %v", err)
	}
	return events, skipped
}

func TestParseClaudeRules(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		wantUsers   int
		wantAssists int
	}{
		{"string prompt", `{"type":"user","message":{"content":"hello there"}}`, 1, 0},
		{"text blocks prompt", `{"type":"user","message":{"content":[{"type":"text","text":"hello"}]}}`, 1, 0},
		{"image only prompt", `{"type":"user","message":{"content":[{"type":"image"}]}}`, 1, 0},
		{"tool result is not a prompt", `{"type":"user","message":{"content":[{"type":"tool_result","content":"x"}]}}`, 0, 0},
		{"isMeta is not a prompt", `{"type":"user","isMeta":true,"message":{"content":"hello"}}`, 0, 0},
		{"command-name", `{"type":"user","message":{"content":"<command-name>/x</command-name>"}}`, 0, 0},
		{"local-command-stdout", `{"type":"user","message":{"content":"<local-command-stdout>x</local-command-stdout>"}}`, 0, 0},
		{"local-command-caveat", `{"type":"user","message":{"content":"<local-command-caveat>x</local-command-caveat>"}}`, 0, 0},
		{"task-notification", `{"type":"user","message":{"content":"<task-notification>x</task-notification>"}}`, 0, 0},
		{"interrupted", `{"type":"user","message":{"content":"[Request interrupted by user]"}}`, 0, 0},
		{"empty text", `{"type":"user","message":{"content":"   "}}`, 0, 0},
		{"sidechain user", `{"type":"user","isSidechain":true,"message":{"content":"hello"}}`, 0, 0},
		{"assistant counted", `{"type":"assistant","message":{"id":"m1","model":"model-alpha","content":[]}}`, 0, 1},
		{"synthetic model ignored", `{"type":"assistant","message":{"id":"m1","model":"<synthetic>","content":[]}}`, 0, 0},
		{"missing model ignored", `{"type":"assistant","message":{"id":"m1","content":[]}}`, 0, 0},
		{"sidechain assistant", `{"type":"assistant","isSidechain":true,"message":{"id":"m1","model":"model-alpha","content":[]}}`, 0, 0},
		{"unknown type ignored", `{"type":"api-request","sessionId":"s"}`, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			events, skipped := parseString(t, tc.line+"\n")
			if skipped != 0 {
				t.Errorf("skipped = %d, want 0", skipped)
			}
			var users, assists int
			for _, e := range events {
				switch e.Role {
				case RoleUser:
					users++
				case RoleAssistant:
					assists++
				}
			}
			if users != tc.wantUsers || assists != tc.wantAssists {
				t.Errorf("users/assistants = %d/%d, want %d/%d", users, assists, tc.wantUsers, tc.wantAssists)
			}
		})
	}
}

func TestParseClaudeFixture(t *testing.T) {
	f, err := os.Open("testdata/claude_basic.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var events []Event
	skipped, err := ParseClaude(f, func(e Event) { events = append(events, e) })
	if err != nil {
		t.Fatalf("ParseClaude: %v", err)
	}
	if skipped != 1 {
		t.Errorf("skipped = %d, want 1 (the non-JSON line)", skipped)
	}

	// Order matters: stats code sorts nothing, it trusts file order.
	want := []struct {
		role  Role
		model string
		id    string
	}{
		{RoleUser, "", ""},
		{RoleAssistant, "model-alpha", "msg_a"},
		{RoleAssistant, "model-beta", "msg_b"},
		{RoleUser, "", ""},
	}
	if len(events) != len(want) {
		t.Fatalf("got %d events, want %d: %+v", len(events), len(want), events)
	}
	for i, w := range want {
		e := events[i]
		if e.Role != w.role || e.Model != w.model || e.MessageID != w.id {
			t.Errorf("event %d = {role %d model %q id %q}, want {role %d model %q id %q}",
				i, e.Role, e.Model, e.MessageID, w.role, w.model, w.id)
		}
		if e.Agent != "claude" || e.SessionID != "s1" {
			t.Errorf("event %d agent/session = %q/%q", i, e.Agent, e.SessionID)
		}
	}

	// The three lines of msg_a merge into one event that keeps the text block.
	if !strings.Contains(events[1].Text, "Sorry") {
		t.Errorf("merged assistant text lost the text block: %q", events[1].Text)
	}
	wantTime := time.Date(2026, 3, 1, 10, 0, 5, 0, time.UTC)
	if !events[1].Time.Equal(wantTime) {
		t.Errorf("merged event time = %v, want first line time %v", events[1].Time, wantTime)
	}
}

func TestParseClaudeDuplicateMessageNotRecounted(t *testing.T) {
	in := `{"type":"assistant","message":{"id":"m1","model":"model-alpha","content":[]}}
{"type":"user","message":{"content":"hi"}}
{"type":"assistant","message":{"id":"m1","model":"model-alpha","content":[]}}
`
	events, _ := parseString(t, in)
	var assists int
	for _, e := range events {
		if e.Role == RoleAssistant {
			assists++
		}
	}
	if assists != 1 {
		t.Errorf("assistant events = %d, want 1", assists)
	}
}

func TestParseClaudeVeryLongLine(t *testing.T) {
	// Real logs have lines of several MB; a bufio.Scanner would choke here.
	big := strings.Repeat("a", 3<<20)
	in := `{"type":"user","message":{"content":"` + big + `"}}` + "\n" +
		`{"type":"user","message":{"content":"after"}}` + "\n"
	events, skipped := parseString(t, in)
	if skipped != 0 || len(events) != 2 {
		t.Fatalf("skipped=%d events=%d, want 0 and 2", skipped, len(events))
	}
}

func TestParseClaudeNoTrailingNewline(t *testing.T) {
	events, _ := parseString(t, `{"type":"user","message":{"content":"last line"}}`)
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
}

func TestParseClaudeErrorHasNoContent(t *testing.T) {
	// Privacy: a bad line must only bump the counter, never leak into errors.
	_, skipped := parseString(t, "super secret prompt text {not json\n")
	if skipped != 1 {
		t.Errorf("skipped = %d, want 1", skipped)
	}
}
