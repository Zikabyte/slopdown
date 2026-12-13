package stats

import (
	"reflect"
	"testing"
)

func TestCandidateWords(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"plain words", "please refactor the login page", []string{"please", "refactor", "login", "page"}},
		{"case is folded", "Refactor REFACTOR refactor", []string{"refactor", "refactor", "refactor"}},
		{"edge punctuation trimmed", `"refactor", (login)! page?`, []string{"refactor", "login", "page"}},
		{"stopwords removed", "the and for that this with yang dan untuk", nil},
		{"too short or too long", "ab ok " + "abcdefghijklmnopqrstu" + " abc", []string{"abc"}},
		{"digits drop the chunk", "version2 abc123 2024 fix", []string{"fix"}},
		{"snake case dropped whole", "my_secret_token fix", []string{"fix"}},
		{"camelCase dropped", "getUserName GitHub iPhone fix", []string{"fix"}},
		{"acronym and capitalised kept", "API Fix", []string{"api", "fix"}},
		{"paths dropped", `C:\Users\someone\proj\main.go /home/me/app src/lib fix`, []string{"fix"}},
		{"dotted and colon chunks dropped", "main.go foo.bar key:value a=b fix", []string{"fix"}},
		{"apostrophes dropped", "don't can't fix", []string{"fix"}},
		{"hyphenated dropped", "well-known fix", []string{"fix"}},
		{"markup dropped", "<div>hello</div> fix", []string{"fix"}},
		{"links dropped", "see https://example.com/page now fix", []string{"fix"}},
		{"fenced code ignored", "alpha\n```\nsecretword inside\n```\nomega", []string{"alpha", "omega"}},
		{"inline code ignored", "call `dangerous` please", []string{"call", "please"}},
		{"indonesian kept", "tolong perbaiki halaman ini", []string{"tolong", "perbaiki", "halaman"}},
		{"unicode letters", "café résumé", []string{"café", "résumé"}},
		{"empty", "", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := candidateWords(tc.in)
			if len(got) == 0 && len(tc.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("candidateWords(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// Account names, paths and keys are the reason the rules are strict.
func TestCandidateWordsNeverYieldPrivateLookingTokens(t *testing.T) {
	text := `C:\Users\mzida_yqzansz\Projects\cli\slopdown and /home/zidane/.ssh/id_rsa ` +
		`token=ghp_AbC123xyz API_KEY=sk-live-0123456789abcdef mzida_yqzansz@example.com ` +
		`AKIAIOSFODNN7EXAMPLE deadbeefcafebabe1234`
	for _, w := range candidateWords(text) {
		t.Errorf("unexpected word %q", w)
	}
}

func TestWordCounterTop(t *testing.T) {
	w := NewWordCounter()
	if got := w.Top(3); len(got) != 0 {
		t.Errorf("empty counter = %v", got)
	}
	w.Add("please fix the bug")
	w.Add("please add tests")
	w.Add("Please, fix it")
	w.Add("refactor bug")

	want := []WordCount{{"please", 3}, {"bug", 2}, {"fix", 2}} // tie: alphabetical
	if got := w.Top(3); !reflect.DeepEqual(got, want) {
		t.Errorf("Top(3) = %v, want %v", got, want)
	}
	if got := w.Top(1); !reflect.DeepEqual(got, want[:1]) {
		t.Errorf("Top(1) = %v, want %v", got, want[:1])
	}
	if got := w.Top(0); got != nil {
		t.Errorf("Top(0) = %v, want nil", got)
	}
	if got := w.Top(-2); got != nil {
		t.Errorf("Top(-2) = %v, want nil", got)
	}
	if got := w.Top(100); len(got) != 6 { // please, fix, bug, add, tests, refactor
		t.Errorf("Top(100) returned %d words, want all 6", len(got))
	}
}

func TestWordCounterTopFewerThanAsked(t *testing.T) {
	w := NewWordCounter()
	w.Add("refactor refactor")
	got := w.Top(3)
	if len(got) != 1 || got[0] != (WordCount{"refactor", 2}) {
		t.Errorf("Top(3) = %v, want just refactor x2", got)
	}
}

func TestWordCounterTieGoesToFirstName(t *testing.T) {
	for i := 0; i < 50; i++ { // map order must not matter
		w := NewWordCounter()
		w.Add("zebra apple zebra apple mango mango")
		want := []WordCount{{"apple", 2}, {"mango", 2}, {"zebra", 2}}
		if got := w.Top(3); !reflect.DeepEqual(got, want) {
			t.Fatalf("Top(3) = %v, want %v", got, want)
		}
	}
}
