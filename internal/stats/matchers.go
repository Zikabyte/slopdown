package stats

import (
	"regexp"
	"strings"
	"unicode"
)

// Everything that decides "is this text an apology / a thank you / shouting"
// lives in this file as plain lists, so it is easy to read, edit and test.

// apologyPhrases are checked in assistant messages.
var apologyPhrases = []string{
	"sorry",
	"apologize", "apologise", "apologized", "apologised", "apologies",
	"my mistake",
	"my bad",
	"i made a mistake",
	"i messed up",
	"maaf", // assistant answering in Indonesian
}

// thanksPhrases are checked in user messages. English and Indonesian.
var thanksPhrases = []string{
	"thank you", "thankyou", "thank u", "thanks", "thx",
	"makasih", "terima kasih", "terimakasih", "trims",
}

const (
	// A message counts as shouting with at least this many letters...
	capsMinLetters = 8
	// ...of which at least this percentage is uppercase.
	capsMinUpperPercent = 70
	// Longer messages are pasted logs or files, not typing.
	capsMaxLines = 40
	// A prompt with fewer words than this is a "short prompt".
	shortPromptWords = 4
)

var (
	apologyRE = phraseRegexp(apologyPhrases)
	thanksRE  = phraseRegexp(thanksPhrases)

	urlRE        = regexp.MustCompile(`(?i)https?://\S+`)
	inlineCodeRE = regexp.MustCompile("`[^`\n]*`")
)

// phraseRegexp matches any phrase as whole words, ignoring case.
func phraseRegexp(phrases []string) *regexp.Regexp {
	quoted := make([]string, len(phrases))
	for i, p := range phrases {
		quoted[i] = regexp.QuoteMeta(p)
	}
	return regexp.MustCompile(`(?i)\b(?:` + strings.Join(quoted, "|") + `)\b`)
}

// IsApology reports whether an assistant message says sorry. Code is ignored.
func IsApology(text string) bool {
	return apologyRE.MatchString(withoutCode(text))
}

// IsThanks reports whether a user message says thank you. Code is ignored.
func IsThanks(text string) bool {
	return thanksRE.MatchString(withoutCode(text))
}

// IsAllCaps reports whether a user message is mostly uppercase letters. Code
// blocks, links and very long pasted text do not count.
func IsAllCaps(text string) bool {
	if strings.Count(text, "\n") >= capsMaxLines {
		return false
	}
	letters, upper := 0, 0
	for _, r := range withoutCode(text) {
		if unicode.IsLetter(r) {
			letters++
			if unicode.IsUpper(r) {
				upper++
			}
		}
	}
	return letters >= capsMinLetters && upper*100 >= letters*capsMinUpperPercent
}

// IsShortPrompt reports whether a prompt has fewer than four words. An empty
// text (for example a pasted screenshot with no words) counts as short.
func IsShortPrompt(text string) bool {
	return len(strings.Fields(text)) < shortPromptWords
}

// withoutCode removes fenced code blocks, inline code and links. What is
// inside them is code or a pasted artifact, not the person's own words.
func withoutCode(text string) string {
	var b strings.Builder
	rest := text
	for {
		i := strings.Index(rest, "```")
		if i < 0 {
			b.WriteString(rest)
			break
		}
		b.WriteString(rest[:i])
		end := strings.Index(rest[i+3:], "```")
		if end < 0 {
			break // an unclosed fence runs to the end of the message
		}
		rest = rest[i+3+end+3:]
		b.WriteByte('\n')
	}
	out := inlineCodeRE.ReplaceAllString(b.String(), " ")
	return urlRE.ReplaceAllString(out, " ")
}
