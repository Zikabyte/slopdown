package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/klauspost/compress/zstd"

	"github.com/zikabyte/slopdown/internal/discover"
)

func copyFixture(t *testing.T, fixture, dest string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", fixture))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseFiles(t *testing.T) {
	dir := t.TempDir()
	var files []discover.File
	for i := 0; i < 5; i++ {
		p := filepath.Join(dir, "claude-"+string(rune('a'+i))+".jsonl")
		copyFixture(t, "claude_basic.jsonl", p)
		files = append(files, discover.File{Agent: discover.Claude, Path: p})
	}
	cx := filepath.Join(dir, "codex.jsonl")
	copyFixture(t, "codex_basic.jsonl", cx)
	files = append(files, discover.File{Agent: discover.Codex, Path: cx})

	raw, _ := os.ReadFile(filepath.Join("testdata", "codex_basic.jsonl"))
	enc, _ := zstd.NewWriter(nil)
	zp := filepath.Join(dir, "codex.jsonl.zst")
	if err := os.WriteFile(zp, enc.EncodeAll(raw, nil), 0o644); err != nil {
		t.Fatal(err)
	}
	files = append(files, discover.File{Agent: discover.Codex, Path: zp, Compressed: true})

	files = append(files,
		discover.File{Agent: discover.Claude, Path: filepath.Join(dir, "missing.jsonl")},
		discover.File{Agent: "nope", Path: cx},
	)

	for _, workers := range []int{0, 1, 3, 16} {
		perAgent := map[string]int{}
		results := ParseFiles(files, workers, func(e Event) { perAgent[e.Agent]++ })

		// claude_basic gives 4 events x 5 files, codex_basic gives 4 x 2 files.
		if perAgent["claude"] != 20 || perAgent["codex"] != 8 {
			t.Errorf("workers=%d: events claude=%d codex=%d, want 20 and 8", workers, perAgent["claude"], perAgent["codex"])
		}
		if len(results) != len(files) {
			t.Fatalf("workers=%d: results=%d, want %d", workers, len(results), len(files))
		}
		for i, r := range results {
			if r.File.Path != files[i].Path {
				t.Errorf("workers=%d: result %d is for %q, want %q", workers, i, r.File.Path, files[i].Path)
			}
			broken := i >= len(files)-2
			if broken != (r.Err != nil) {
				t.Errorf("workers=%d: file %d err=%v, want error=%v", workers, i, r.Err, broken)
			}
			if !broken && r.Skipped != 1 {
				t.Errorf("workers=%d: file %d skipped=%d, want 1", workers, i, r.Skipped)
			}
		}
	}
}

func TestParseFilesEmpty(t *testing.T) {
	if got := ParseFiles(nil, 4, func(Event) { t.Error("emit called") }); len(got) != 0 {
		t.Errorf("results = %d, want 0", len(got))
	}
}
