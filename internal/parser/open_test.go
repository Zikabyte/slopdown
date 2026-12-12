package parser

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/klauspost/compress/zstd"

	"github.com/zikabyte/slopdown/internal/discover"
)

func TestOpenPlainAndCompressedGiveSameEvents(t *testing.T) {
	raw, err := os.ReadFile("testdata/codex_basic.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()

	plain := filepath.Join(dir, "rollout.jsonl")
	if err := os.WriteFile(plain, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	enc, err := zstd.NewWriter(nil)
	if err != nil {
		t.Fatal(err)
	}
	packed := filepath.Join(dir, "rollout.jsonl.zst")
	if err := os.WriteFile(packed, enc.EncodeAll(raw, nil), 0o644); err != nil {
		t.Fatal(err)
	}

	count := func(f discover.File) (events, skipped int) {
		rc, err := Open(f)
		if err != nil {
			t.Fatalf("Open(%s): %v", f.Path, err)
		}
		defer rc.Close()
		skipped, err = ParseCodex(rc, func(Event) { events++ })
		if err != nil {
			t.Fatalf("ParseCodex: %v", err)
		}
		return events, skipped
	}

	pe, ps := count(discover.File{Path: plain})
	ze, zs := count(discover.File{Path: packed, Compressed: true})
	if pe != 4 || ps != 1 {
		t.Errorf("plain: events=%d skipped=%d, want 4 and 1", pe, ps)
	}
	if pe != ze || ps != zs {
		t.Errorf("compressed differs: events=%d skipped=%d, want %d and %d", ze, zs, pe, ps)
	}
}

func TestOpenErrors(t *testing.T) {
	if _, err := Open(discover.File{Path: filepath.Join(t.TempDir(), "missing.jsonl")}); err == nil {
		t.Error("expected an error for a missing file")
	}

	bad := filepath.Join(t.TempDir(), "bad.jsonl.zst")
	if err := os.WriteFile(bad, []byte("this is not zstd"), 0o644); err != nil {
		t.Fatal(err)
	}
	rc, err := Open(discover.File{Path: bad, Compressed: true})
	if err != nil {
		return // failing early is fine
	}
	defer rc.Close()
	if _, err := io.ReadAll(rc); err == nil {
		t.Error("expected a read error for a corrupt zstd file")
	}
}
