package ui

import "strings"

// modelFamily says which agent icon goes with a model name: "claude",
// "codex" for OpenAI's models, or "" when it is not known.
func modelFamily(id string) string {
	id = strings.ToLower(id)
	switch {
	case strings.HasPrefix(id, "claude"):
		return "claude"
	case strings.HasPrefix(id, "gpt"), strings.Contains(id, "codex"):
		return "codex"
	}
	return ""
}
