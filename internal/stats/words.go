package stats

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	minWordLetters = 3
	maxWordLetters = 20
)

// WordCounter finds the single most-used word in prompts.
//
// Privacy: this is the one place where words are counted, and the table
// stays unexported on purpose. The only things that ever leave are the
// winner and its count, via Top.
type WordCounter struct {
	counts map[string]int
}

// NewWordCounter returns an empty counter.
func NewWordCounter() *WordCounter {
	return &WordCounter{counts: map[string]int{}}
}

// Add counts the words of one prompt.
func (w *WordCounter) Add(text string) {
	for _, word := range candidateWords(text) {
		w.counts[word]++
	}
}

// Top returns the most-used word and how often it appeared. Ties go to the
// alphabetically first word. An empty counter returns "" and 0.
func (w *WordCounter) Top() (word string, count int) {
	for candidate, n := range w.counts {
		if n > count || (n == count && candidate < word) {
			word, count = candidate, n
		}
	}
	return word, count
}

// candidateWords returns the lowercase words of a prompt that are fit to be
// shown on a slide.
//
// The rule is strict on purpose, because file paths, identifiers, keys and
// account names must never win. The text is split on whitespace first, and a
// chunk is dropped as a whole (not split into pieces) when, after trimming
// punctuation at its edges, it still holds anything other than letters:
// digits, "_", "/", "\", ".", ":", "=", quotes and so on. Code, links and
// fenced blocks are removed beforehand. Mixed capitals (camelCase, PascalCase)
// are dropped; plain Words and ACRONYMS are kept.
func candidateWords(text string) []string {
	var out []string
	for _, chunk := range strings.Fields(withoutCode(text)) {
		if strings.ContainsAny(chunk, "<>") {
			continue // markup
		}
		chunk = strings.TrimFunc(chunk, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		})
		if !onlyLetters(chunk) || hasMixedCapitals(chunk) {
			continue
		}
		if n := utf8.RuneCountInString(chunk); n < minWordLetters || n > maxWordLetters {
			continue
		}
		word := strings.ToLower(chunk)
		if _, skip := stopwords[word]; skip {
			continue
		}
		out = append(out, word)
	}
	return out
}

func onlyLetters(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

// hasMixedCapitals reports camelCase and PascalCase. A word that is all
// uppercase, or only has its first letter uppercase, is fine.
func hasMixedCapitals(s string) bool {
	upper, lower := 0, 0
	for i, r := range s {
		switch {
		case unicode.IsUpper(r):
			if i > 0 {
				upper++
			}
		case unicode.IsLower(r):
			lower++
		}
	}
	// "HELLO": every later letter is upper, none lower. "Hello": none upper.
	return upper > 0 && lower > 0
}
