package stats

import (
	"strings"
	"unicode"
)

// ModelTitle turns a model id into a short name for the podium, such as
// "claude-opus-5-5" into "Opus 5.5". The icon already says "Claude", so the
// vendor word is dropped. Unknown ids are shown as they are, title-cased.
func ModelTitle(id string) string {
	id = strings.ToLower(strings.TrimSpace(id))
	if id == "" {
		return "—"
	}
	tokens := strings.Split(id, "-")

	if tokens[0] == "claude" {
		var words, nums []string
		for _, tok := range tokens[1:] {
			switch {
			case isDigits(tok) && len(tok) >= 6: // a date stamp
			case isDigits(tok):
				nums = append(nums, tok)
			default:
				words = append(words, titleCase(tok))
			}
		}
		out := strings.Join(words, " ")
		if len(nums) > 0 {
			out += " " + strings.Join(nums, ".")
		}
		return strings.TrimSpace(out)
	}

	if tokens[0] == "gpt" && len(tokens) > 1 && isVersion(tokens[1]) {
		out := "GPT-" + tokens[1]
		for _, tok := range tokens[2:] {
			out += " " + titleCase(tok)
		}
		return out
	}

	words := make([]string, len(tokens))
	for i, tok := range tokens {
		words[i] = titleCase(tok)
	}
	return strings.Join(words, " ")
}

func titleCase(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// isVersion is true for things like "5" and "5.5".
func isVersion(s string) bool {
	return s != "" && isDigits(strings.ReplaceAll(s, ".", ""))
}

// ModelFamily says which agent a model belongs to: "claude", "codex" for
// OpenAI's models, or "" when it is not known. The slideshow and the share
// card use it to pick an icon.
func ModelFamily(id string) string {
	id = strings.ToLower(id)
	switch {
	case strings.HasPrefix(id, "claude"):
		return "claude"
	case strings.HasPrefix(id, "gpt"), strings.Contains(id, "codex"):
		return "codex"
	}
	return ""
}
