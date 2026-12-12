//go:build debug

package cmd

import (
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/spf13/cobra"

	"github.com/zikabyte/slopdown/internal/parser"
	"github.com/zikabyte/slopdown/internal/stats"
)

// debugCmd is developer-only (see AGENTS.md 4.6). It prints counts, dates and
// model names, never message text.
var debugCmd = &cobra.Command{
	Use:   "debug",
	Short: "Developer diagnostics for the log parsers (debug builds only)",
	RunE:  runDebug,
}

func init() {
	// --file and --agent are temporary: the folder walk replaces them later.
	debugCmd.Flags().String("file", "", "path of one session log file to parse")
	debugCmd.Flags().String("agent", "claude", "which parser to use: claude or codex")
	rootCmd.AddCommand(debugCmd)
}

func runDebug(c *cobra.Command, args []string) error {
	path, _ := c.Flags().GetString("file")
	agent, _ := c.Flags().GetString("agent")
	if path == "" {
		return fmt.Errorf("pass --file <session log>, the folder walk is not built yet")
	}

	var parse func(f *os.File, emit func(parser.Event)) (int, error)
	switch agent {
	case "claude":
		parse = func(f *os.File, emit func(parser.Event)) (int, error) { return parser.ParseClaude(f, emit) }
	case "codex":
		parse = func(f *os.File, emit func(parser.Event)) (int, error) { return parser.ParseCodex(f, emit) }
	default:
		return fmt.Errorf("unknown --agent %q (use claude or codex)", agent)
	}

	f, err := os.Open(path) // read-only: agent logs are never modified
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}
	defer f.Close()

	var prompts, assistants, unknownModel int
	var first, last time.Time
	models := stats.ModelCounts{}

	start := time.Now()
	skipped, err := parse(f, func(e parser.Event) {
		if !e.Time.IsZero() {
			if first.IsZero() || e.Time.Before(first) {
				first = e.Time
			}
			if e.Time.After(last) {
				last = e.Time
			}
		}
		switch e.Role {
		case parser.RoleUser:
			prompts++
		case parser.RoleAssistant:
			assistants++
			if e.Model == "" {
				unknownModel++
			} else {
				models[e.Model]++
			}
		}
	})
	if err != nil {
		return err
	}
	elapsed := time.Since(start)

	out := c.OutOrStdout()
	fmt.Fprintf(out, "agent:              %s\n", agent)
	fmt.Fprintf(out, "prompts:            %d\n", prompts)
	fmt.Fprintf(out, "assistant messages: %d\n", assistants)
	fmt.Fprintf(out, "lines skipped:      %d (not valid JSON)\n", skipped)
	if !first.IsZero() {
		fmt.Fprintf(out, "first event:        %s\n", first.Local().Format("2006-01-02"))
		fmt.Fprintf(out, "last event:         %s\n", last.Local().Format("2006-01-02"))
	}

	names := make([]string, 0, len(models))
	for name := range models {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		if models[names[i]] != models[names[j]] {
			return models[names[i]] > models[names[j]]
		}
		return names[i] < names[j]
	})
	fmt.Fprintln(out, "models seen:")
	for _, name := range names {
		fmt.Fprintf(out, "  %-28s %d\n", name, models[name])
	}
	if unknownModel > 0 {
		fmt.Fprintf(out, "  %-28s %d\n", "(model not announced yet)", unknownModel)
	}

	if name, share := stats.FavoriteModel(models); name != "" {
		fmt.Fprintf(out, "favorite model:     %s (%.0f%%)\n", name, share*100)
	} else {
		fmt.Fprintln(out, "favorite model:     none found")
	}
	fmt.Fprintf(out, "parsed in:          %s\n", elapsed.Round(time.Millisecond))
	return nil
}
