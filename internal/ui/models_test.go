package ui

import (
	"testing"

	"github.com/zikabyte/slopdown/internal/stats"
)

func TestModelTitleAndFamily(t *testing.T) {
	tests := []struct {
		id, title, family string
	}{
		{"claude-opus-5-5", "Opus 5.5", "claude"},
		{"claude-sonnet-5", "Sonnet 5", "claude"},
		{"claude-3-5-sonnet-20241022", "Sonnet 3.5", "claude"},
		{"claude-opus-4-1-20250805", "Opus 4.1", "claude"},
		{"gpt-5.5-codex", "GPT-5.5 Codex", "codex"},
		{"gpt-5", "GPT-5", "codex"},
		{"gemini-3-pro", "Gemini 3 Pro", ""},
		{"", "—", ""},
	}
	for _, tc := range tests {
		if got := stats.ModelTitle(tc.id); got != tc.title {
			t.Errorf("ModelTitle(%q) = %q, want %q", tc.id, got, tc.title)
		}
		if got := modelFamily(tc.id); got != tc.family {
			t.Errorf("modelFamily(%q) = %q, want %q", tc.id, got, tc.family)
		}
	}
}
