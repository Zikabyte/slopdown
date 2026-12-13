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
	Type  string          `json:"type"`
	Text  string          `json:"text"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

// claudeEditInput is the only part of a tool call we read. Decoding into this
// struct means file contents (Write.content, Edit.new_string) are never kept.
type claudeEditInput struct {
	FilePath     string `json:"file_path"`
	NotebookPath string `json:"notebook_path"`
}

// claudeEditTools are the tool calls that change a file.
var claudeEditTools = map[string]bool{
	"Edit":         true,
	"Write":        true,
	"MultiEdit":    true,
	"NotebookEdit": true,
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
	parts := claudeContent(rec.Message.Content)
	text := parts.Text
	id := rec.Message.ID

	if pending != nil && id != "" && pending.MessageID == id {
		if text != "" {
			pending.Text += "\n" + text
		}
		pending.EditExts = append(pending.EditExts, parts.EditExts...)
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
		EditExts:  parts.EditExts,
	}
}

// claudePrompt reports whether a "user" line is something the person typed.
func claudePrompt(rec claudeLine) (Event, bool) {
	if rec.IsMeta {
		return Event{}, false
	}
	parts := claudeContent(rec.Message.Content)
	if !parts.OK || parts.HasToolResult {
		return Event{}, false
	}
	text, hasImage := parts.Text, parts.HasImage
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

// claudeParts is what we keep from one message.content value.
type claudeParts struct {
	Text          string
	HasImage      bool
	HasToolResult bool
	EditExts      []string // one per file edit tool call
	OK            bool     // false when content has an unknown shape
}

// claudeContent reads message.content, which is either a plain string or a
// list of typed blocks.
func claudeContent(raw json.RawMessage) claudeParts {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return claudeParts{}
	}
	switch raw[0] {
	case '"':
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			return claudeParts{}
		}
		return claudeParts{Text: text, OK: true}
	case '[':
		var blocks []claudeBlock
		if err := json.Unmarshal(raw, &blocks); err != nil {
			return claudeParts{}
		}
		p := claudeParts{OK: true}
		var texts []string
		for _, b := range blocks {
			switch b.Type {
			case "text":
				texts = append(texts, b.Text)
			case "image":
				p.HasImage = true
			case "tool_result":
				p.HasToolResult = true
			case "tool_use":
				if ext := claudeEditExt(b); ext != "" {
					p.EditExts = append(p.EditExts, ext)
				}
			}
		}
		p.Text = strings.Join(texts, "\n")
		return p
	}
	return claudeParts{}
}

// claudeEditExt returns the extension of the file an edit tool call touches.
func claudeEditExt(b claudeBlock) string {
	if !claudeEditTools[b.Name] {
		return ""
	}
	var in claudeEditInput
	if json.Unmarshal(b.Input, &in) != nil {
		return ""
	}
	if in.FilePath != "" {
		return fileExt(in.FilePath)
	}
	return fileExt(in.NotebookPath)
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
