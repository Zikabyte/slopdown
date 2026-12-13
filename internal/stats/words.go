package stats

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	minWordLetters = 3
	maxWordLetters = 20
)

// WordCount is one word and how many times it was used.
type WordCount struct {
	Word  string
	Count int
}

// WordCounter finds the most-used words in prompts.
//
// Privacy: this is the one place where words are counted, and the table
// stays unexported on purpose. The only things that ever leave are the few
// winners and their counts, via Top.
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

// Top returns up to n of the most-used words, the most used first. Ties go
// to the alphabetically first word. It returns fewer than n when fewer words
// were seen, and nothing when n is 0 or less.
func (w *WordCounter) Top(n int) []WordCount {
	if n <= 0 {
		return nil
	}
	all := make([]WordCount, 0, len(w.counts))
	for word, count := range w.counts {
		all = append(all, WordCount{word, count})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Count != all[j].Count {
			return all[i].Count > all[j].Count
		}
		return all[i].Word < all[j].Word
	})
	if len(all) > n {
		all = all[:n]
	}
	return all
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
