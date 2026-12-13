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
	writeDebug(&buf, scanHome(home, opts), opts)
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
	writeDebug(&buf, scanHome(t.TempDir(), opts), opts)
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
