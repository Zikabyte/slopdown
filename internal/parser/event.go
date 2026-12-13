// Package parser turns agent log files into normalized Events.
package parser

import "time"

// Role says who produced an Event.
type Role int

const (
	RoleUser Role = iota + 1
	RoleAssistant
	// RoleTool is an agent tool call that carries no message of its own (for
	// example a Codex patch). It is not a message, so it must not be counted as
	// one; it only carries EditExts and a timestamp.
	RoleTool
)

// Event is one normalized message from an agent log.
//
// Text is held in memory only: stats code reads it to update counters and
// then drops it. It must never be printed, stored or put in an error.
type Event struct {
	Agent     string
	SessionID string
	MessageID string // assistant dedupe key; empty for user events
	Time      time.Time
	Role      Role
	Model     string // assistant events only
	Text      string

	// EditExts holds the lowercase extension (".go") of every file the agent
	// edited or created in this event, one entry per edit. Only the extension
	// is kept; the path itself never leaves the parser.
	EditExts []string
}
