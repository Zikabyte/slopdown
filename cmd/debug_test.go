//go:build debug

package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zikabyte/slopdown/internal/water"
)

func TestDebugReport(t *testing.T) {
	home := t.TempDir()
	writeLog(t, home, ".claude/projects/p/s1.jsonl",
		`{"type":"user","sessionId":"s1","timestamp":"2026-06-15T12:00:00Z","message":{"content":"super secret prompt"}}`,
		`{"type":"assistant","sessionId":"s1","timestamp":"2026-06-15T12:00:05Z","message":{"id":"m1","model":"model-a","content":[{"type":"text","text":"secret reply"}]}}`,
	)
	writeLog(t, home, ".codex/sessions/2026/06/15/rollout.jsonl",
		`{"type":"session_meta","payload":{"id":"c1","source":"vscode"}}`,
		`{"type":"response_item","timestamp":"2026-06-15T13:00:00Z","payload":{"type":"message","role":"user","id":"u1","content":[{"type":"input_text","text":"hi"}]}}`,
	)

	opts, _ := buildOptions(2026, "all", water.DefaultMLPerPrompt)
	var buf bytes.Buffer
	writeDebug(&buf, scanHome(home, opts), opts, false)
	out := buf.String()

	for _, want := range []string{
		"== Claude Code ==",
		"== Codex ==",
		"prompts:            2 (claude 1, codex 1)",
		"favorite model:     model-a (100%)",
		"== Slide readiness ==",
		"4 Your top programming language",
		"== Timing ==",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report is missing %q:\n%s", want, out)
		}
	}
	for _, leak := range []string{"secret", home} {
		if strings.Contains(out, leak) {
			t.Errorf("report leaks %q:\n%s", leak, out)
		}
	}
}

func TestDebugMissingAgent(t *testing.T) {
	opts, _ := buildOptions(2026, "codex", water.DefaultMLPerPrompt)
	var buf bytes.Buffer
	writeDebug(&buf, scanHome(t.TempDir(), opts), opts, false)
	out := buf.String()
	if !strings.Contains(out, "found:              false") || !strings.Contains(out, "MISS") {
		t.Errorf("unexpected report:\n%s", out)
	}
	if strings.Contains(out, "Claude Code") {
		t.Errorf("--agent codex should not report Claude Code:\n%s", out)
	}
}

func TestScanOneFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "one.jsonl")
	line := `{"type":"user","sessionId":"s1","timestamp":"2026-06-15T12:00:00Z","message":{"content":"hello"}}` + "\n"
	if err := os.WriteFile(p, []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}

	all, _ := buildOptions(2026, "all", water.DefaultMLPerPrompt)
	if _, err := scanOneFile(p, all); err == nil {
		t.Error("--agent all with --file should be an error")
	}

	claude, _ := buildOptions(2026, "claude", water.DefaultMLPerPrompt)
	res, err := scanOneFile(p, claude)
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary.TotalPrompts() != 1 {
		t.Errorf("prompts = %d, want 1", res.Summary.TotalPrompts())
	}

	if _, err := scanOneFile(filepath.Join(t.TempDir(), "nope.jsonl"), claude); err == nil {
		t.Error("a missing file should be an error")
	}
}

func recapFixtureHome(t *testing.T) string {
	home := t.TempDir()
	writeLog(t, home, ".claude/projects/p/s1.jsonl",
		`{"type":"user","sessionId":"s1","timestamp":"2026-06-15T12:00:00Z","message":{"content":"zebra zebra zebra please mango mango"}}`,
		`{"type":"assistant","sessionId":"s1","timestamp":"2026-06-15T12:01:00Z","message":{"id":"m1","model":"model-a","content":[`+
			`{"type":"text","text":"Sorry about that."},`+
			`{"type":"tool_use","id":"t1","name":"Edit","input":{"file_path":"/secret/app.go"}}]}}`,
	)
	return home
}

func TestDebugRecapHidesTheTopWordsByDefault(t *testing.T) {
	opts, _ := buildOptions(2026, "all", water.DefaultMLPerPrompt)
	res := scanHome(recapFixtureHome(t), opts)

	var hidden, shown bytes.Buffer
	writeDebug(&hidden, res, opts, false)
	writeDebug(&shown, res, opts, true)

	for _, word := range []string{"zebra", "mango", "please"} {
		if strings.Contains(hidden.String(), word) {
			t.Errorf("%q leaked without --show-top-words:\n%s", word, hidden.String())
		}
	}
	if !strings.Contains(hidden.String(), "used 3, 2, 1 times (add --show-top-words to see them)") {
		t.Errorf("missing hidden-words line:\n%s", hidden.String())
	}
	if !strings.Contains(shown.String(), `"zebra" x3, "mango" x2, "please" x1`) {
		t.Errorf("the words should show with --show-top-words:\n%s", shown.String())
	}
	if strings.Contains(shown.String(), "secret") {
		t.Errorf("a file path leaked:\n%s", shown.String())
	}
}

func TestDebugRecapSection(t *testing.T) {
	opts, _ := buildOptions(2026, "all", water.DefaultMLPerPrompt)
	var buf bytes.Buffer
	writeDebug(&buf, scanHome(recapFixtureHome(t), opts), opts, false)
	out := buf.String()
	for _, want := range []string{
		"== Recap (the numbers behind each slide) ==",
		"3 favorite model:    model-a (100% of usage)",
		"4 top language:      Go (100% of 1 edits)",
		"5 water wasted:      ~0 mL at 0.26 mL per prompt (less than a glass of water)",
		"8 other stats:       1 apologies, 0 thank-yous, 0 ALL CAPS, longest streak 1 days",
		"9 slop index:",
		"ok   4 Your top programming language",
		"Short prompts:",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report is missing %q:\n%s", want, out)
		}
	}
}

func TestDebugReadinessFlagsMissingData(t *testing.T) {
	opts, _ := buildOptions(2026, "all", water.DefaultMLPerPrompt)
	var buf bytes.Buffer
	writeDebug(&buf, scanHome(t.TempDir(), opts), opts, false)
	for _, want := range []string{"MISS 4 Your top programming language", "MISS 9 Your Slop Index"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("report is missing %q:\n%s", want, buf.String())
		}
	}
}
