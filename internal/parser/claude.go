package parser

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

const agentClaude = "claude"

// claudeInjectedPrefixes mark "user" lines that Claude Code wrote itself and
// that are still left after stripContext (for example a tag that was never
// closed). They are not things the user typed, so they are not prompts.
var claudeInjectedPrefixes = []string{
	"<command-name>",
	"<command-message>",
	"<local-command-stdout>",
	"<local-command-caveat>",
	"<task-notification>",
	"<system-reminder>",
	"[Request interrupted by user",
}

type claudeLine struct {
	Type        string `json:"type"`
	IsMeta      bool   `json:"isMeta"`
	IsSidechain bool   `json:"isSidechain"`
	SessionID   string `json:"sessionId"`
	Timestamp   string `json:"timestamp"`
	Message     struct {
		ID      string          `json:"id"`
		Model   string          `json:"model"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type claudeBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ParseClaude streams one Claude Code session file and calls emit for every
// real user prompt and every assistant message, in file order.
//
// Lines that are not valid JSON are counted in skipped. Records of other
// types (attachments, api requests, titles, ...) are ignored silently.
// Subagent traffic (isSidechain) is dropped: those prompts are written by the
// agent, not by the user.
func ParseClaude(r io.Reader, emit func(Event)) (skipped int, err error) {
	// Lines can be several MB, so use ReadBytes (no fixed line limit).
	br := bufio.NewReaderSize(r, 1<<20)

	// Claude Code writes one line per content block, so one assistant message
	// can span several lines that share message.id. Merge consecutive lines
	// into one Event and remember seen ids so a message is never counted twice.
	var pending *Event
	seen := map[string]struct{}{}
	flush := func() {
		if pending != nil {
			emit(*pending)
			pending = nil
		}
	}

	for {
		line, readErr := br.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			var rec claudeLine
			if jsonErr := json.Unmarshal(line, &rec); jsonErr != nil {
				skipped++
			} else if !rec.IsSidechain {
				switch rec.Type {
				case "user":
					flush()
					if ev, ok := claudePrompt(rec); ok {
						emit(ev)
					}
				case "assistant":
					pending = claudeAssistant(rec, pending, seen, emit)
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			flush()
			return skipped, fmt.Errorf("read claude log: %w", readErr)
		}
	}
	flush()
	return skipped, nil
}

// claudeAssistant folds one assistant line into the pending message and
// returns the new pending message.
func claudeAssistant(rec claudeLine, pending *Event, seen map[string]struct{}, emit func(Event)) *Event {
	model := rec.Message.Model
	// "<synthetic>" is Claude Code's own placeholder (errors, interrupts).
	if model == "" || model == "<synthetic>" {
		return pending
	}
	text, _, _, _ := claudeContent(rec.Message.Content)
	id := rec.Message.ID

	if pending != nil && id != "" && pending.MessageID == id {
		if text != "" {
			pending.Text += "\n" + text
		}
		return pending
	}
	if pending != nil {
		emit(*pending)
	}
	if id != "" {
		if _, dup := seen[id]; dup {
			return nil
		}
		seen[id] = struct{}{}
	}
	return &Event{
		Agent:     agentClaude,
		SessionID: rec.SessionID,
		MessageID: id,
		Time:      parseTime(rec.Timestamp),
		Role:      RoleAssistant,
		Model:     model,
		Text:      text,
	}
}

// claudePrompt reports whether a "user" line is something the person typed.
func claudePrompt(rec claudeLine) (Event, bool) {
	if rec.IsMeta {
		return Event{}, false
	}
	text, hasImage, hasToolResult, ok := claudeContent(rec.Message.Content)
	if !ok || hasToolResult {
		return Event{}, false
	}
	// IDE extensions put context blocks next to the typed text, so clean it
	// first and judge what is left.
	text = stripContext(text)
	if hasAnyPrefix(text, claudeInjectedPrefixes) {
		return Event{}, false
	}
	if text == "" && !hasImage {
		return Event{}, false
	}
	return Event{
		Agent:     agentClaude,
		SessionID: rec.SessionID,
		Time:      parseTime(rec.Timestamp),
		Role:      RoleUser,
		Text:      text,
	}, true
}

// claudeContent reads message.content, which is either a plain string or a
// list of typed blocks.
func claudeContent(raw json.RawMessage) (text string, hasImage, hasToolResult, ok bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return "", false, false, false
	}
	switch raw[0] {
	case '"':
		if err := json.Unmarshal(raw, &text); err != nil {
			return "", false, false, false
		}
		return text, false, false, true
	case '[':
		var blocks []claudeBlock
		if err := json.Unmarshal(raw, &blocks); err != nil {
			return "", false, false, false
		}
		var parts []string
		for _, b := range blocks {
			switch b.Type {
			case "text":
				parts = append(parts, b.Text)
			case "image":
				hasImage = true
			case "tool_result":
				hasToolResult = true
			}
		}
		return strings.Join(parts, "\n"), hasImage, hasToolResult, true
	}
	return "", false, false, false
}

// parseTime returns the zero time for a missing or malformed timestamp
// instead of failing the whole line.
func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}
	}
	return t
}
