//go:build debug

package cmd

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zikabyte/slopdown/internal/discover"
	"github.com/zikabyte/slopdown/internal/stats"
)

// debugCmd is developer-only (see AGENTS.md 4.6). It prints counts, dates,
// model names and folder paths, never message text.
var debugCmd = &cobra.Command{
	Use:   "debug",
	Short: "Developer diagnostics for the log parsers (debug builds only)",
	RunE:  runDebug,
}

func init() {
	debugCmd.Flags().String("file", "", "parse just this one log file (needs --agent claude or codex)")
	rootCmd.AddCommand(debugCmd)
}

func runDebug(c *cobra.Command, args []string) error {
	opts, err := readOptions(c)
	if err != nil {
		return err
	}
	file, _ := c.Flags().GetString("file")

	var res *scanResult
	if file != "" {
		res, err = scanOneFile(file, opts)
	} else {
		res, err = scan(opts)
	}
	if err != nil {
		return err
	}
	writeDebug(c.OutOrStdout(), res, opts)
	return nil
}

// scanOneFile parses a single log file, which is handy for chasing one odd
// session. Which parser to use cannot be guessed, so --agent must be explicit.
func scanOneFile(path string, opts options) (*scanResult, error) {
	if opts.Agent == agentAll {
		return nil, fmt.Errorf("--file needs --agent claude or --agent codex, so I know which parser to use")
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("check log file: %w", err)
	}
	f := discover.File{
		Agent:      opts.Agent,
		Path:       path,
		Size:       info.Size(),
		Compressed: strings.HasSuffix(strings.ToLower(path), ".zst"),
	}
	src := discover.Source{Agent: opts.Agent, Found: true, Files: []discover.File{f}}
	res := scanSources([]discover.Source{src}, opts.Year)
	res.Home, _ = os.UserHomeDir()
	return res, nil
}

func writeDebug(w io.Writer, res *scanResult, opts options) {
	fmt.Fprintf(w, "slopdown debug  year=%d  agent=%s\n", res.Year, opts.Agent)

	for _, src := range res.Sources {
		writeDebugAgent(w, res, src)
	}

	fmt.Fprintln(w, "\n== Totals ==")
	var parts []string
	for _, src := range res.Sources {
		parts = append(parts, fmt.Sprintf("%s %s", src.Agent, formatInt(res.Summary.Agent(src.Agent).Prompts)))
	}
	fmt.Fprintf(w, "prompts:            %s (%s)\n", formatInt(res.Summary.TotalPrompts()), strings.Join(parts, ", "))

	fmt.Fprintln(w, "\n== Slide readiness ==")
	for _, r := range slideReadiness(res.Summary) {
		fmt.Fprintf(w, "%-4s %-34s %s\n", r.Status, r.Slide, r.Note)
	}

	fmt.Fprintln(w, "\n== Timing ==")
	fmt.Fprintf(w, "discover:           %s\n", res.FindTime.Round(time.Millisecond))
	fmt.Fprintf(w, "parse:              %s\n", res.ParseTime.Round(time.Millisecond))
}

func writeDebugAgent(w io.Writer, res *scanResult, src discover.Source) {
	fmt.Fprintf(w, "\n== %s ==\n", agentLabel(src.Agent))
	fmt.Fprintf(w, "found:              %t\n", src.Found)
	if !src.Found {
		for _, d := range src.Dirs {
			fmt.Fprintf(w, "looked in:          %s\n", displayPath(res.Home, d))
		}
		return
	}
	for _, d := range src.Roots {
		fmt.Fprintf(w, "folder:             %s\n", displayPath(res.Home, d))
	}

	totals := totalsOf(src.Files)
	fmt.Fprintf(w, "log files:          %d (%s)\n", len(src.Files), formatBytes(totals.Size))
	if src.Agent == discover.Claude {
		fmt.Fprintf(w, "subagent files:     %d\n", totals.Subagents)
	}
	if src.Agent == discover.Codex {
		fmt.Fprintf(w, "zstd files:         %d\n", totals.Compressed)
	}

	var unreadable, skipped int
	for _, fr := range res.resultsFor(src.Agent) {
		if fr.Err != nil {
			unreadable++
		}
		skipped += fr.Skipped
	}

	a := res.Summary.Agent(src.Agent)
	if !a.First.IsZero() {
		fmt.Fprintf(w, "first event:        %s\n", a.First.Format("2006-01-02"))
		fmt.Fprintf(w, "last event:         %s\n", a.Last.Format("2006-01-02"))
	}
	fmt.Fprintf(w, "sessions:           %s\n", formatInt(a.Sessions()))
	fmt.Fprintf(w, "prompts:            %s\n", formatInt(a.Prompts))
	fmt.Fprintf(w, "assistant messages: %s\n", formatInt(a.Assistants))
	fmt.Fprintf(w, "lines skipped:      %d (not valid JSON)\n", skipped)
	fmt.Fprintf(w, "files unreadable:   %d\n", unreadable)
	fmt.Fprintf(w, "left out:           %d outside %d, %d without timestamp\n", a.OutOfYear, res.Year, a.Undated)

	fmt.Fprintln(w, "models seen:")
	names := make([]string, 0, len(a.Models))
	for name := range a.Models {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		if a.Models[names[i]] != a.Models[names[j]] {
			return a.Models[names[i]] > a.Models[names[j]]
		}
		return names[i] < names[j]
	})
	for _, name := range names {
		fmt.Fprintf(w, "  %-28s %s\n", name, formatInt(a.Models[name]))
	}
	if a.UnknownModel > 0 {
		fmt.Fprintf(w, "  %-28s %s\n", "(model not announced yet)", formatInt(a.UnknownModel))
	}
	if len(names) == 0 && a.UnknownModel == 0 {
		fmt.Fprintln(w, "  (none)")
	}
	if name, share := stats.FavoriteModel(a.Models); name != "" {
		fmt.Fprintf(w, "favorite model:     %s (%.0f%%)\n", name, share*100)
	}
}

type slideCheck struct {
	Status string // ok, MISS or ?
	Slide  string
	Note   string
}

// slideReadiness answers one question: do the logs contain what each slide
// needs? It only looks at counters, so it is safe to print.
func slideReadiness(s *stats.Summary) []slideCheck {
	var dated, sessions, assistants int
	for _, a := range s.ByAgent {
		dated += a.Dated
		sessions += a.Sessions()
		assistants += a.Assistants
	}
	prompts := s.TotalPrompts()
	models := len(s.AllModels())

	check := func(ok bool, slide, needs string) slideCheck {
		if ok {
			return slideCheck{"ok", slide, needs + " found"}
		}
		return slideCheck{"MISS", slide, needs + " not found"}
	}
	return []slideCheck{
		check(dated > 0 && sessions > 0, "1 Hours spent with AI", "timestamps and sessions"),
		check(dated > 0, "2 Your activity this year", "timestamps"),
		check(models > 0, "3 Your favorite model", "model names"),
		{"?", "4 Your top programming language", "not checked yet: tool calls are not parsed until the stats milestone"},
		check(prompts > 0, "5 Estimated water wasted", "prompt count"),
		check(prompts > 0, "6 Your most-used word", "prompt text"),
		check(dated > 0 && sessions > 0, "7 Late-night coding sessions", "timestamps and sessions"),
		check(prompts > 0 && assistants > 0, "8 Other stats", "prompts and assistant messages"),
	}
}
