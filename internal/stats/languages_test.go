package stats

import (
	"math"
	"testing"
)

func TestLanguageOf(t *testing.T) {
	tests := []struct {
		ext, want string
	}{
		{".go", "Go"},
		{".py", "Python"},
		{".jsx", "JavaScript"},
		{".tsx", "TypeScript"},
		{".dart", "Dart"},
		{".html", "HTML"},
		{".scss", "CSS"},
		{".kts", "Kotlin"},
		{".ps1", "PowerShell"},
		{".md", ""},
		{".txt", ""},
		{".json", ""},
		{".yml", ""},
		{".yaml", ""},
		{".svg", ""},
		{".srt", ""},
		{".unknown", ""},
		{"", ""},
		{".GO", ""}, // callers pass lowercase extensions
	}
	for _, tc := range tests {
		if got := LanguageOf(tc.ext); got != tc.want {
			t.Errorf("LanguageOf(%q) = %q, want %q", tc.ext, got, tc.want)
		}
	}
}

func TestTopLanguage(t *testing.T) {
	tests := []struct {
		name      string
		in        LanguageCounts
		wantName  string
		wantShare float64
	}{
		{"nil", nil, "", 0},
		{"empty", LanguageCounts{}, "", 0},
		{"single", LanguageCounts{"Go": 4}, "Go", 1},
		{"winner", LanguageCounts{"Dart": 6, "Python": 3, "CSS": 1}, "Dart", 0.6},
		{"tie goes to first name", LanguageCounts{"Python": 2, "Go": 2}, "Go", 0.5},
		{"zero and negative ignored", LanguageCounts{"Go": 0, "Rust": -2, "C": 1}, "C", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for i := 0; i < 50; i++ { // map order must not matter
				name, share := TopLanguage(tc.in)
				if name != tc.wantName || math.Abs(share-tc.wantShare) > 1e-9 {
					t.Fatalf("got (%q, %v), want (%q, %v)", name, share, tc.wantName, tc.wantShare)
				}
			}
		})
	}
}

func TestTopLanguages(t *testing.T) {
	counts := LanguageCounts{"Python": 3, "Go": 3, "Dart": 6, "CSS": 1, "Rust": 0}
	for i := 0; i < 50; i++ { // map order must not matter
		got := TopLanguages(counts, 3)
		want := []LanguageShare{{"Dart", 6.0 / 13}, {"Go", 3.0 / 13}, {"Python", 3.0 / 13}}
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		for j := range want {
			if got[j].Name != want[j].Name || math.Abs(got[j].Share-want[j].Share) > 1e-9 {
				t.Fatalf("got %v, want %v (ties go to the first name)", got, want)
			}
		}
	}
	if got := TopLanguages(counts, 10); len(got) != 4 {
		t.Errorf("asking for more than exist gave %d, want the 4 with edits", len(got))
	}
	if got := TopLanguages(nil, 3); len(got) != 0 {
		t.Errorf("nil gave %v, want none", got)
	}
}

func TestLanguagesIsSortedAndUnique(t *testing.T) {
	got := Languages()
	if len(got) < 30 {
		t.Fatalf("only %d languages", len(got))
	}
	for i := 1; i < len(got); i++ {
		if got[i-1] >= got[i] {
			t.Fatalf("not sorted and unique at %q, %q", got[i-1], got[i])
		}
	}
}
