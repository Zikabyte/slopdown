package parser

import (
	"os"
	"strings"
	"testing"
)

func parseCodexString(t *testing.T, input string) ([]Event, int) {
	t.Helper()
	var events []Event
	skipped, err := ParseCodex(strings.NewReader(input), func(e Event) { events = append(events, e) })
	if err != nil {
		t.Fatalf("ParseCodex: %v", err)
	}
	return events, skipped
}

func TestParseCodexRules(t *testing.T) {
	msg := func(role, id, blocks string) string {
		return `{"type":"response_item","timestamp":"2026-12-05T09:00:00Z","payload":{"type":"message","role":"` + role + `","id":"` + id + `","content":[` + blocks + `]}}`
	}
	tests := []struct {
		name        string
		line        string
		wantUsers   int
		wantAssists int
	}{
		{"user prompt", msg("user", "u1", `{"type":"input_text","text":"hello"}`), 1, 0},
		{"image only prompt", msg("user", "u1", `{"type":"input_image"}`), 1, 0},
		{"environment_context", msg("user", "u1", `{"type":"input_text","text":"<environment_context>x</environment_context>"}`), 0, 0},
		{"question reply", msg("user", "u1", `{"type":"input_text","text":"<send_user_message_question_reply>x"}`), 0, 0},
		{"agents.md injection", msg("user", "u1", `{"type":"input_text","text":"# AGENTS.md instructions for x"}`), 0, 0},
		{"empty user", msg("user", "u1", `{"type":"input_text","text":" "}`), 0, 0},
		{"developer ignored", msg("developer", "d1", `{"type":"input_text","text":"rules"}`), 0, 0},
		{"assistant counted", msg("assistant", "a1", `{"type":"output_text","text":"hi"}`), 0, 1},
		{"non-message item ignored", `{"type":"response_item","payload":{"type":"function_call","id":"f1"}}`, 0, 0},
		{"unknown record ignored", `{"type":"world_state","payload":{}}`, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			events, skipped := parseCodexString(t, tc.line+"\n")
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

func TestParseCodexFixture(t *testing.T) {
	f, err := os.Open("testdata/codex_basic.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var events []Event
	skipped, err := ParseCodex(f, func(e Event) { events = append(events, e) })
	if err != nil {
		t.Fatalf("ParseCodex: %v", err)
	}
	if skipped != 1 {
		t.Errorf("skipped = %d, want 1", skipped)
	}

	want := []struct {
		role  Role
		model string
	}{
		{RoleUser, ""},
		{RoleAssistant, "model-gamma"}, // model comes from the latest turn_context
		{RoleAssistant, "model-delta"},
		{RoleUser, ""},
	}
	if len(events) != len(want) {
		t.Fatalf("got %d events, want %d: %+v", len(events), len(want), events)
	}
	for i, w := range want {
		e := events[i]
		if e.Role != w.role || e.Model != w.model {
			t.Errorf("event %d = {role %d model %q}, want {role %d model %q}", i, e.Role, e.Model, w.role, w.model)
		}
		if e.Agent != "codex" || e.SessionID != "c1" {
			t.Errorf("event %d agent/session = %q/%q", i, e.Agent, e.SessionID)
		}
	}
}

func TestParseCodexSkipsSubagentSessions(t *testing.T) {
	for _, source := range []string{
		`{"subagent":{"thread_spawn":{"parent_thread_id":"p1"}}}`,
		`{"subagent":{"other":"guardian"}}`,
	} {
		in := `{"type":"session_meta","payload":{"id":"s","source":` + source + `}}` + "\n" +
			`{"type":"response_item","payload":{"type":"message","role":"user","id":"u1","content":[{"type":"input_text","text":"hi"}]}}` + "\n"
		events, _ := parseCodexString(t, in)
		if len(events) != 0 {
			t.Errorf("source %s: got %d events, want 0", source, len(events))
		}
	}
}

func TestParseCodexDuplicateAssistantIDNotRecounted(t *testing.T) {
	line := `{"type":"response_item","payload":{"type":"message","role":"assistant","id":"a1","content":[{"type":"output_text","text":"x"}]}}` + "\n"
	events, _ := parseCodexString(t, line+line)
	if len(events) != 1 {
		t.Errorf("events = %d, want 1", len(events))
	}
}

func TestParseCodexVeryLongLine(t *testing.T) {
	big := strings.Repeat("a", 3<<20)
	in := `{"type":"response_item","payload":{"type":"function_call_output","output":"` + big + `"}}` + "\n" +
		`{"type":"response_item","payload":{"type":"message","role":"user","id":"u1","content":[{"type":"input_text","text":"after"}]}}`
	events, skipped := parseCodexString(t, in)
	if skipped != 0 || len(events) != 1 {
		t.Fatalf("skipped=%d events=%d, want 0 and 1", skipped, len(events))
	}
}
