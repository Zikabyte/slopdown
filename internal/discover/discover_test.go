package discover

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, home, rel, content string) {
	t.Helper()
	p := filepath.Join(home, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixtureHome(t *testing.T) string {
	home := t.TempDir()
	write(t, home, ".claude/projects/proj-a/s1.jsonl", "{}\n")
	write(t, home, ".claude/projects/proj-a/s1/subagents/agent-1.jsonl", "{}\n")
	write(t, home, ".claude/projects/proj-a/notes.txt", "ignore me")
	write(t, home, ".codex/sessions/2026/12/05/rollout-a.jsonl", "{}\n")
	write(t, home, ".codex/sessions/2026/07/01/rollout-b.jsonl.zst", "zst")
	write(t, home, ".codex/archived_sessions/rollout-c.JSONL", "{}\n")
	write(t, home, ".codex/sessions/readme.md", "ignore me")
	return home
}

func TestFindClaude(t *testing.T) {
	srcs := Find(fixtureHome(t), Claude)
	if len(srcs) != 1 {
		t.Fatalf("sources = %d, want 1", len(srcs))
	}
	s := srcs[0]
	if !s.Found || len(s.Files) != 2 {
		t.Fatalf("found=%v files=%d, want true and 2", s.Found, len(s.Files))
	}
	var subagents int
	for _, f := range s.Files {
		if f.Agent != Claude {
			t.Errorf("agent = %q", f.Agent)
		}
		if f.Subagent {
			subagents++
		}
		if f.Size != 3 {
			t.Errorf("size = %d, want 3", f.Size)
		}
	}
	if subagents != 1 {
		t.Errorf("subagent files = %d, want 1", subagents)
	}
}

func TestFindCodex(t *testing.T) {
	srcs := Find(fixtureHome(t), Codex)
	s := srcs[0]
	if !s.Found || len(s.Files) != 3 {
		t.Fatalf("found=%v files=%d, want true and 3", s.Found, len(s.Files))
	}
	var zst int
	for _, f := range s.Files {
		if f.Compressed {
			zst++
		}
		if f.Subagent {
			t.Errorf("codex file %s flagged as subagent", f.Path)
		}
	}
	if zst != 1 {
		t.Errorf("compressed files = %d, want 1", zst)
	}
	if len(s.Dirs) != 2 || len(s.Roots) != 2 {
		t.Errorf("dirs=%d roots=%d, want sessions + archived_sessions for both", len(s.Dirs), len(s.Roots))
	}
}

func TestFindAllAgentsKeepsOrder(t *testing.T) {
	srcs := Find(fixtureHome(t), Agents...)
	if len(srcs) != 2 || srcs[0].Agent != Claude || srcs[1].Agent != Codex {
		t.Fatalf("unexpected sources: %+v", srcs)
	}
}

func TestFindMissingFolders(t *testing.T) {
	srcs := Find(t.TempDir(), Agents...)
	for _, s := range srcs {
		if s.Found || len(s.Files) != 0 {
			t.Errorf("%s: found=%v files=%d, want false and 0", s.Agent, s.Found, len(s.Files))
		}
		if len(s.Roots) != 0 {
			t.Errorf("%s: Roots = %v, want none", s.Agent, s.Roots)
		}
		if len(s.Dirs) == 0 {
			t.Errorf("%s: Dirs should still list where we looked", s.Agent)
		}
	}
}

func TestFindIgnoresUnknownAgent(t *testing.T) {
	if got := Find(t.TempDir(), "nope"); len(got) != 0 {
		t.Errorf("got %d sources for unknown agent, want 0", len(got))
	}
}

func TestFindIsReadOnly(t *testing.T) {
	home := fixtureHome(t)
	p := filepath.Join(home, ".codex", "sessions", "2026", "12", "05", "rollout-a.jsonl")
	before, _ := os.Stat(p)
	Find(home, Agents...)
	after, _ := os.Stat(p)
	if !before.ModTime().Equal(after.ModTime()) || before.Size() != after.Size() {
		t.Error("discovery changed a log file")
	}
}

func TestFindRootsListsOnlyExistingFolders(t *testing.T) {
	home := t.TempDir()
	write(t, home, ".codex/sessions/2026/rollout.jsonl", "{}\n")
	s := Find(home, Codex)[0]
	if len(s.Dirs) != 2 || len(s.Roots) != 1 || filepath.Base(s.Roots[0]) != "sessions" {
		t.Errorf("dirs=%v roots=%v, want 2 dirs and only sessions as a root", s.Dirs, s.Roots)
	}
}
