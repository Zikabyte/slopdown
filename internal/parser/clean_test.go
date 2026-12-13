package parser

import "testing"

func TestStripContext(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain text untouched", "fix the login bug", "fix the login bug"},
		{"ide block before text", "<ide_opened_file>The user opened /secret/path.go</ide_opened_file>\nfix it", "fix it"},
		{"block after text", "fix it\n<system-reminder>be careful</system-reminder>", "fix it"},
		{"several blocks", "<ide_selection>x</ide_selection> hi <system-reminder>y</system-reminder>", "hi"},
		{"same tag twice", "<system-reminder>a</system-reminder> ok <system-reminder>b</system-reminder>", "ok"},
		{"only context", "<local-command-stdout>output</local-command-stdout>", ""},
		{"unclosed tag stays", "<system-reminder>never closed", "<system-reminder>never closed"},
		{"pasted xml stays", "<div>hello</div>", "<div>hello</div>"},
		{"unknown tag stays", "<mytag>keep me</mytag>", "<mytag>keep me</mytag>"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := stripContext(tc.in); got != tc.want {
				t.Errorf("stripContext(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestClaudePromptTextIsCleaned(t *testing.T) {
	in := `{"type":"user","message":{"content":[` +
		`{"type":"text","text":"<ide_opened_file>The user opened the file C:\\Users\\someone\\x.go</ide_opened_file>"},` +
		`{"type":"text","text":"<system-reminder>reminder</system-reminder>"},` +
		`{"type":"text","text":"oke local saja deh"}]}}` + "\n"
	events, _ := parseString(t, in)
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1 (the prompt must still count)", len(events))
	}
	if got := events[0].Text; got != "oke local saja deh" {
		t.Errorf("Text = %q, want only what the user typed", got)
	}
}

func TestClaudeContextOnlyMessageIsNotAPrompt(t *testing.T) {
	for _, in := range []string{
		`{"type":"user","message":{"content":[{"type":"text","text":"<system-reminder>x</system-reminder>"}]}}`,
		`{"type":"user","message":{"content":"<command-name>/model</command-name><command-args>x</command-args>"}}`,
		`{"type":"user","message":{"content":"<system-reminder>never closed"}}`,
	} {
		if events, _ := parseString(t, in+"\n"); len(events) != 0 {
			t.Errorf("%s: got %d events, want 0", in, len(events))
		}
	}
}

func TestClaudePromptAfterReminderIsKept(t *testing.T) {
	// A prompt that starts with a harness block used to be dropped whole.
	in := `{"type":"user","message":{"content":"<system-reminder>r</system-reminder>\nplease add tests"}}` + "\n"
	events, _ := parseString(t, in)
	if len(events) != 1 || events[0].Text != "please add tests" {
		t.Fatalf("events = %+v, want one prompt with the typed text", events)
	}
}

func TestCodexPromptTextIsCleaned(t *testing.T) {
	line := `{"type":"response_item","payload":{"type":"message","role":"user","id":"u1","content":[` +
		`{"type":"input_text","text":"<environment_context>cwd</environment_context>"},` +
		`{"type":"input_text","text":"refactor this <response-annotations>meta</response-annotations>"}]}}` + "\n"
	events, _ := parseCodexString(t, line)
	if len(events) != 1 || events[0].Text != "refactor this" {
		t.Fatalf("events = %+v, want one prompt with the typed text", events)
	}
}
