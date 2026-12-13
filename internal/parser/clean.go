package parser

import "strings"

// contextTags are wrapper tags that agent harnesses (IDE extensions, hooks,
// slash commands) add around or next to what the user typed. Their content
// is context, not a prompt: it can hold file paths, account names and file
// contents, so it must never reach the stats.
//
// Only listed tags are removed. Tags the user pasted themselves (XML, JSX)
// are left alone. Add new harness tags here when a log shows one.
var contextTags = []string{
	"ide_opened_file",
	"ide_selection",
	"ide_diagnostics",
	"system-reminder",
	"tools-used-before-summary",
	"response-annotations",
	"user-prompt-submit-hook",
	"command-name",
	"command-message",
	"command-args",
	"local-command-stdout",
	"local-command-caveat",
	"task-notification",
	"environment_context",
	"send_user_message_question_reply",
	"turn_aborted",
	"user_instructions",
	"INSTRUCTIONS",
}

// stripContext removes every complete <tag>...</tag> block of a known
// harness tag. A tag that is opened but never closed is left in place, so
// callers can still notice it.
func stripContext(s string) string {
	for _, tag := range contextTags {
		open, closing := "<"+tag+">", "</"+tag+">"
		for {
			i := strings.Index(s, open)
			if i < 0 {
				break
			}
			j := strings.Index(s[i:], closing)
			if j < 0 {
				break
			}
			s = s[:i] + s[i+j+len(closing):]
		}
	}
	return strings.TrimSpace(s)
}

// hasAnyPrefix reports whether s starts with one of the prefixes.
func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
