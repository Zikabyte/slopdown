package stats

import (
	"strings"
	"testing"
)

func TestIsApology(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{"Sorry about that, fixed now.", true},
		{"I apologize for the confusion.", true},
		{"Apologies, that was wrong.", true},
		{"My mistake, let me redo it.", true},
		{"Maaf, saya salah.", true},
		{"Done. All tests pass.", false},
		{"sorrowful tune", false}, // whole words only
		{"```\nprintln(\"sorry\")\n```\nDone.", false},
		{"Use `sorry()` here.", false},
		{"", false},
	}
	for _, tc := range tests {
		if got := IsApology(tc.text); got != tc.want {
			t.Errorf("IsApology(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestIsThanks(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{"thanks!", true},
		{"Thank you so much", true},
		{"makasih ya", true},
		{"Terima kasih banyak", true},
		{"thx", true},
		{"thankless job", false},
		{"fix the bug", false},
		{"see https://example.com/thanks", false},
		{"", false},
	}
	for _, tc := range tests {
		if got := IsThanks(tc.text); got != tc.want {
			t.Errorf("IsThanks(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestIsAllCaps(t *testing.T) {
	tests := []struct {
		name string
		text string
		want bool
	}{
		{"shouting", "FIX THIS NOW", true},
		{"shouting with punctuation", "WHY IS THIS STILL BROKEN?!", true},
		{"too few letters", "FIX IT", false},
		{"normal sentence", "Please fix the login page", false},
		{"one capital word", "I love PHP so much really", false},
		{"caps inside code block", "```\nERROR FAILED TO CONNECT\n```\nok", false},
		{"caps inside inline code", "run `GOOS=LINUX GOARCH=AMD64` please", false},
		{"caps in a link", "open HTTPS://EXAMPLE.COM/ABCDEFGH", false},
		{"long paste", strings.Repeat("ERROR LINE\n", 50), false},
		{"empty", "", false},
		{"indonesian shouting", "KENAPA MASIH ERROR", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsAllCaps(tc.text); got != tc.want {
				t.Errorf("IsAllCaps(%q) = %v, want %v", tc.text, got, tc.want)
			}
		})
	}
}

func TestIsAllCapsBoundary(t *testing.T) {
	// 10 letters: 7 upper = 70% (counts), 6 upper = 60% (does not).
	if !IsAllCaps("ABCDEFGhij") {
		t.Error("70% uppercase with 10 letters should count")
	}
	if IsAllCaps("ABCDEFghij") {
		t.Error("60% uppercase should not count")
	}
	// 7 letters is below the minimum even when all uppercase.
	if IsAllCaps("ABCDEFG") {
		t.Error("7 letters is below the 8 letter minimum")
	}
	if !IsAllCaps("ABCDEFGH") {
		t.Error("8 uppercase letters should count")
	}
}

func TestIsShortPrompt(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{"", true},
		{"   ", true},
		{"fix it", true},
		{"yes do it", true},
		{"please fix this bug", false},
		{"oke local saja deh", false},
		{"a\nb\nc", true},
		{"one two three four", false},
	}
	for _, tc := range tests {
		if got := IsShortPrompt(tc.text); got != tc.want {
			t.Errorf("IsShortPrompt(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestWithoutCode(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"plain", "plain"},
		{"a ```x``` b", "a \n b"},
		{"before ```never closed", "before "},
		{"a `x` b", "a   b"},
		{"see https://example.com/x now", "see   now"},
	}
	for _, tc := range tests {
		if got := withoutCode(tc.in); got != tc.want {
			t.Errorf("withoutCode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
