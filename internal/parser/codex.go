package parser

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
)

const agentCodex = "codex"

// codexInjectedPrefixes mark "user" messages that Codex wrote itself and that
// are still left after stripContext.
var codexInjectedPrefixes = []string{
	"<environment_context>",
	"<send_user_message_question_reply>",
	"<turn_aborted>",
	"<user_instructions>",
	"<INSTRUCTIONS>",
	"# AGENTS.md instructions",
	"[Request interrupted by user",
}

type codexLine struct {
	Type      string          `json:"type"`
	Timestamp string          `json:"timestamp"`
	Payload   json.RawMessage `json:"payload"`
}

type codexMeta struct {
	ID        string          `json:"id"`
	SessionID string          `json:"session_id"`
	Source    json.RawMessage `json:"source"`
}

type codexTurnContext struct {
	Model string `json:"model"`
}

type codexItem struct {
	Type    string          `json:"type"`
	Role    string          `json:"role"`
	ID      string          `json:"id"`
	Content json.RawMessage `json:"content"`
	Input   json.RawMessage `json:"input"` // custom_tool_call: the tool's input text
}

// codexPatchHeader matches the file lines of an apply_patch patch. Only Add
// and Update count as edits; Delete removes a file instead of writing code.
var codexPatchHeader = regexp.MustCompile(`(?m)^\*\*\* (?:Add|Update) File: (.+?)\s*$`)

type codexBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ParseCodex streams one Codex rollout file (plain JSONL) and calls emit for
// every real user prompt and every assistant message, in file order.
//
// Codex does not put the model on messages. It is announced by "turn_context"
// records, so the parser remembers the latest one and stamps it on assistant
// events. Both commentary and final-answer messages count as assistant
// messages. Sessions spawned by another agent (source.subagent, which
// includes the "guardian" auto-reviewer) are skipped entirely, because their
// prompts are written by the agent, not by the user.
func ParseCodex(r io.Reader, emit func(Event)) (skipped int, err error) {
	br := bufio.NewReaderSize(r, 1<<20)

	var sessionID, model string
	seen := map[string]struct{}{}

	for {
		line, readErr := br.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			var rec codexLine
			if jsonErr := json.Unmarshal(line, &rec); jsonErr != nil {
				skipped++
			} else {
				switch rec.Type {
				case "session_meta":
					var m codexMeta
					if json.Unmarshal(rec.Payload, &m) == nil {
						if isCodexSubagent(m.Source) {
							return skipped, nil
						}
						sessionID = m.ID
						if sessionID == "" {
							sessionID = m.SessionID
						}
					}
				case "turn_context":
					var tc codexTurnContext
					if json.Unmarshal(rec.Payload, &tc) == nil && tc.Model != "" {
						model = tc.Model
					}
				case "response_item":
					if ev, ok := codexMessage(rec, sessionID, model, seen); ok {
						emit(ev)
					}
				}
			}
		}
		if readErr == io.EOF {
			return skipped, nil
		}
		if readErr != nil {
			return skipped, fmt.Errorf("read codex log: %w", readErr)
		}
	}
}

// isCodexSubagent reports whether session_meta.source is an object with a
// "subagent" key. Human sessions use a plain string such as "vscode".
func isCodexSubagent(source json.RawMessage) bool {
	source = bytes.TrimSpace(source)
	if len(source) == 0 || source[0] != '{' {
		return false
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(source, &obj) != nil {
		return false
	}
	_, ok := obj["subagent"]
	return ok
}

func codexMessage(rec codexLine, sessionID, model string, seen map[string]struct{}) (Event, bool) {
	var item codexItem
	if json.Unmarshal(rec.Payload, &item) != nil {
		return Event{}, false
	}
	if item.Type == "custom_tool_call" {
		return codexEdit(rec, item, sessionID)
	}
	if item.Type != "message" {
		return Event{}, false
	}
	if item.Role != "user" && item.Role != "assistant" {
		return Event{}, false // developer messages are instructions, not chat
	}
	text, hasImage := codexContent(item.Content)

	if item.Role == "assistant" {
		if item.ID != "" {
			if _, dup := seen[item.ID]; dup {
				return Event{}, false
			}
			seen[item.ID] = struct{}{}
		}
		return Event{
			Agent:     agentCodex,
			SessionID: sessionID,
			MessageID: item.ID,
			Time:      parseTime(rec.Timestamp),
			Role:      RoleAssistant,
			Model:     model,
			Text:      text,
		}, true
	}

	text = stripContext(text)
	if hasAnyPrefix(text, codexInjectedPrefixes) {
		return Event{}, false
	}
	if text == "" && !hasImage {
		return Event{}, false
	}
	return Event{
		Agent:     agentCodex,
		SessionID: sessionID,
		Time:      parseTime(rec.Timestamp),
		Role:      RoleUser,
		Text:      text,
	}, true
}

func codexContent(raw json.RawMessage) (text string, hasImage bool) {
	var blocks []codexBlock
	if json.Unmarshal(raw, &blocks) != nil {
		return "", false
	}
	var parts []string
	for _, b := range blocks {
		switch b.Type {
		case "input_text", "output_text":
			parts = append(parts, b.Text)
		case "input_image":
			hasImage = true
		}
	}
	return strings.Join(parts, "\n"), hasImage
}

// codexEdit turns a tool call that carries an apply_patch patch into a
// RoleTool event holding the extensions of the files it writes. Codex runs
// patches through a generic tool (currently "exec"), so the patch headers are
// recognised instead of the tool name.
func codexEdit(rec codexLine, item codexItem, sessionID string) (Event, bool) {
	var input string
	if json.Unmarshal(item.Input, &input) != nil || !strings.Contains(input, "*** ") {
		return Event{}, false
	}
	var exts []string
	for _, m := range codexPatchHeader.FindAllStringSubmatch(input, -1) {
		if ext := fileExt(m[1]); ext != "" {
			exts = append(exts, ext)
		}
	}
	if len(exts) == 0 {
		return Event{}, false
	}
	return Event{
		Agent:     agentCodex,
		SessionID: sessionID,
		Time:      parseTime(rec.Timestamp),
		Role:      RoleTool,
		EditExts:  exts,
	}, true
}
