package cmd

import "testing"

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		in   int64
		want string
	}{
		{0, "0 B"},
		{1023, "1023 B"},
		{1024, "1 KB"},
		{150 * 1024, "150 KB"},
		{3 * 1024 * 1024 / 2, "1.5 MB"},
		{110 * 1024 * 1024, "110 MB"},
		{5 * 1024 * 1024 * 1024, "5.0 GB"},
	}
	for _, tc := range tests {
		if got := formatBytes(tc.in); got != tc.want {
			t.Errorf("formatBytes(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatInt(t *testing.T) {
	tests := map[int]string{0: "0", 999: "999", 1000: "1,000", 1647: "1,647", 1234567: "1,234,567", -4321: "-4,321"}
	for in, want := range tests {
		if got := formatInt(in); got != want {
			t.Errorf("formatInt(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestDisplayPath(t *testing.T) {
	if got := displayPath("/home/me", "/home/me/.claude/projects"); got != "~/.claude/projects" {
		t.Errorf("got %q", got)
	}
	if got := displayPath("/home/me", "/elsewhere/x"); got != "/elsewhere/x" {
		t.Errorf("got %q", got)
	}
	if got := displayPath("", "/x"); got != "/x" {
		t.Errorf("got %q", got)
	}
}

func TestCount(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{{0, "0 prompts"}, {1, "1 prompt"}, {2, "2 prompts"}, {1647, "1,647 prompts"}}
	for _, tc := range tests {
		if got := count(tc.n, "prompt"); got != tc.want {
			t.Errorf("count(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}
