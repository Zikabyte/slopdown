package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/zikabyte/slopdown/internal/discover"
)

// agentLabel is the name people know the agent by.
func agentLabel(agent string) string {
	switch agent {
	case discover.Claude:
		return "Claude Code"
	case discover.Codex:
		return "Codex"
	}
	return agent
}

// displayPath shortens the home folder to "~" so output pasted into an issue
// does not carry the user's account name.
func displayPath(home, path string) string {
	if home != "" && strings.HasPrefix(path, home) {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}

// formatBytes prints sizes the way people read them: 12 KB, 3.4 MB, 1.2 GB.
func formatBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	size := float64(n)
	for _, suffix := range []string{"KB", "MB", "GB"} {
		size /= unit
		if size < unit || suffix == "GB" {
			if size >= 100 || suffix == "KB" {
				return fmt.Sprintf("%.0f %s", size, suffix)
			}
			return fmt.Sprintf("%.1f %s", size, suffix)
		}
	}
	return ""
}

// formatInt adds thousands separators: 1647 -> 1,647.
func formatInt(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		s = "-" + s
	}
	return s
}

// count formats "1 session" or "2 sessions" with thousands separators.
func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return formatInt(n) + " " + noun + "s"
}
