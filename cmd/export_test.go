package cmd

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestParseFormats(t *testing.T) {
	tests := []struct {
		in      string
		want    []string
		wantErr string
	}{
		{"all", []string{"instagram", "linkedin", "x"}, ""},
		{" ALL ", []string{"instagram", "linkedin", "x"}, ""},
		{"x", []string{"x"}, ""},
		{"LinkedIn", []string{"linkedin"}, ""},
		{"tiktok", nil, `unknown --format "tiktok"`},
		{"", nil, "unknown --format"},
	}
	for _, tc := range tests {
		got, err := parseFormats(tc.in)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("parseFormats(%q) error = %v, want %q", tc.in, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseFormats(%q): %v", tc.in, err)
			continue
		}
		var ids []string
		for _, f := range got {
			ids = append(ids, f.ID)
		}
		if strings.Join(ids, ",") != strings.Join(tc.want, ",") {
			t.Errorf("parseFormats(%q) = %v, want %v", tc.in, ids, tc.want)
		}
	}
}

// exportOutput runs the export command on a fresh command, so the flag
// values of one test do not leak into the next.
func exportOutput(t *testing.T, args ...string) (string, error) {
	t.Helper()
	c := &cobra.Command{Use: "export", Args: cobra.NoArgs, RunE: runExport, SilenceUsage: true, SilenceErrors: true}
	addPersistentFlags(c)
	addExportFlags(c)
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetArgs(args)
	err := c.Execute()
	return out.String(), err
}

func TestExportDemoWritesTheCards(t *testing.T) {
	t.Chdir(t.TempDir())
	out, err := exportOutput(t, "--demo", "--year", "2026")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"slopdown-2026-instagram.png", "slopdown-2026-linkedin.png", "slopdown-2026-x.png"} {
		if _, err := os.Stat(name); err != nil {
			t.Errorf("%s was not written: %v", name, err)
		}
		if !strings.Contains(out, "saved "+name) {
			t.Errorf("output does not mention %s:\n%s", name, out)
		}
	}
}

func TestExportOneFormat(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := exportOutput(t, "--demo", "--year", "2025", "--format", "x"); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "slopdown-2025-x.png" {
		t.Errorf("want only slopdown-2025-x.png, got %v", entries)
	}
}

func TestExportRejectsABadFormatBeforeReadingLogs(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := exportOutput(t, "--format", "tiktok"); err == nil || !strings.Contains(err.Error(), "unknown --format") {
		t.Errorf("error = %v, want an unknown format message", err)
	}
	entries, _ := os.ReadDir(".")
	if len(entries) != 0 {
		t.Errorf("nothing should be written, got %v", entries)
	}
}
