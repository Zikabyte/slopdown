package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/zikabyte/slopdown/internal/water"
)

func doctorOutput(t *testing.T, home string, year int, agent string) string {
	t.Helper()
	opts, err := buildOptions(year, agent, water.DefaultMLPerPrompt)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	writeDoctor(&buf, scanHome(home, opts))
	return buf.String()
}

func TestDoctorFound(t *testing.T) {
	home := t.TempDir()
	writeLog(t, home, ".claude/projects/p/s1.jsonl",
		`{"type":"user","sessionId":"s1","timestamp":"2026-06-15T12:00:00Z","message":{"content":"super secret prompt"}}`,
		`not json`,
	)
	writeLog(t, home, ".claude/projects/p/s1/subagents/a.jsonl", `{"type":"mode"}`)

	out := doctorOutput(t, home, 2026, "all")
	for _, want := range []string{
		"[ok] Claude Code",
		"2 (1 subagent)",
		"1 session, 1 prompt, 0 responses",
		"1 line(s) skipped",
		"[--] Codex",
		"not found. Looked in:",
		"Total: 1 prompt in 2026",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output is missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, home) {
		t.Errorf("output leaks the home folder path:\n%s", out)
	}
	if strings.Contains(out, "secret") {
		t.Errorf("output leaks prompt text:\n%s", out)
	}
}

func TestDoctorNothingFound(t *testing.T) {
	out := doctorOutput(t, t.TempDir(), 2026, "all")
	if !strings.Contains(out, "No agent logs found") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestDoctorWrongYear(t *testing.T) {
	home := t.TempDir()
	writeLog(t, home, ".claude/projects/p/s1.jsonl",
		`{"type":"user","sessionId":"s1","timestamp":"2026-06-15T12:00:00Z","message":{"content":"hello"}}`)
	out := doctorOutput(t, home, 2025, "claude")
	if !strings.Contains(out, "no prompts in 2025. Try --year 2024?") {
		t.Errorf("unexpected output:\n%s", out)
	}
	if strings.Contains(out, "Codex") {
		t.Errorf("--agent claude should not mention Codex:\n%s", out)
	}
}
