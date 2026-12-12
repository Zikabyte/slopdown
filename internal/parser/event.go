// Package parser turns agent log files into normalized Events.
package parser

import "time"

// Role says who produced an Event.
type Role int

const (
	RoleUser Role = iota + 1
	RoleAssistant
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
}
