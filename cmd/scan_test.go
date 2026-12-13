package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zikabyte/slopdown/internal/water"
)

func writeLog(t *testing.T, home, rel string, lines ...string) {
	t.Helper()
	p := filepath.Join(home, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	var data []byte
	for _, l := range lines {
		data = append(data, l...)
		data = append(data, '\n')
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanHome(t *testing.T) {
	home := t.TempDir()
	writeLog(t, home, ".claude/projects/p/s1.jsonl",
		`{"type":"user","sessionId":"s1","timestamp":"2026-06-15T12:00:00Z","message":{"content":"hello"}}`,
		`{"type":"assistant","sessionId":"s1","timestamp":"2026-06-15T12:00:05Z","message":{"id":"m1","model":"model-a","content":[]}}`,
		`not json`,
	)
	writeLog(t, home, ".claude/projects/p/s1/subagents/a.jsonl",
		`{"type":"user","isSidechain":true,"sessionId":"s1","timestamp":"2026-06-15T12:01:00Z","message":{"content":"agent prompt"}}`,
	)
	writeLog(t, home, ".codex/sessions/2026/06/15/rollout.jsonl",
		`{"type":"session_meta","payload":{"id":"c1","source":"vscode"}}`,
		`{"type":"turn_context","payload":{"model":"model-b"}}`,
		`{"type":"response_item","timestamp":"2026-06-15T13:00:00Z","payload":{"type":"message","role":"user","id":"u1","content":[{"type":"input_text","text":"hi"}]}}`,
	)

	opts, err := buildOptions(2026, "all", water.DefaultMLPerPrompt)
	if err != nil {
		t.Fatal(err)
	}
	res := scanHome(home, opts)

	if res.Home != home || len(res.Sources) != 2 || len(res.Results) != 3 {
		t.Fatalf("home=%q sources=%d results=%d, want %q, 2, 3", res.Home, len(res.Sources), len(res.Results), home)
	}
	if got := res.Summary.TotalPrompts(); got != 2 {
		t.Errorf("total prompts = %d, want 2 (subagent prompt must not count)", got)
	}
	cl := res.Summary.Agent("claude")
	if cl.Assistants != 1 || cl.Sessions() != 1 || cl.Models["model-a"] != 1 {
		t.Errorf("claude = assistants %d sessions %d models %v", cl.Assistants, cl.Sessions(), cl.Models)
	}
	if len(res.resultsFor("claude")) != 2 || len(res.resultsFor("codex")) != 1 {
		t.Errorf("resultsFor split is wrong")
	}
	var skipped int
	for _, r := range res.resultsFor("claude") {
		skipped += r.Skipped
	}
	if skipped != 1 {
		t.Errorf("skipped lines = %d, want 1", skipped)
	}

	// The recap sees the same events as the summary.
	rr := res.Recap.Result()
	if rr.Prompts != 2 || rr.Assistants != 1 || rr.FavoriteModel != "model-a" || rr.Sessions != 2 {
		t.Errorf("recap = prompts %d assistants %d model %q sessions %d, want 2, 1, model-a, 2", rr.Prompts, rr.Assistants, rr.FavoriteModel, rr.Sessions)
	}

	// Same logs, other year: everything is dated, but outside the year.
	other := scanHome(home, options{Year: 2025, Agents: opts.Agents})
	if other.Summary.TotalPrompts() != 0 || other.Summary.Agent("claude").OutOfYear == 0 {
		t.Errorf("year filter failed: prompts=%d outOfYear=%d", other.Summary.TotalPrompts(), other.Summary.Agent("claude").OutOfYear)
	}
}

func TestScanHomeNothingThere(t *testing.T) {
	opts, _ := buildOptions(2026, "all", water.DefaultMLPerPrompt)
	res := scanHome(t.TempDir(), opts)
	if len(res.Results) != 0 || res.Summary.TotalPrompts() != 0 {
		t.Errorf("expected an empty scan, got %d results", len(res.Results))
	}
	for _, s := range res.Sources {
		if s.Found {
			t.Errorf("%s reported as found", s.Agent)
		}
	}
}
