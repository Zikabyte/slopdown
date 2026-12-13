//go:build debug

package cmd

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zikabyte/slopdown/internal/discover"
	"github.com/zikabyte/slopdown/internal/stats"
	"github.com/zikabyte/slopdown/internal/water"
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
	debugCmd.Flags().Bool("show-top-words", false, "also print the most-used words (off by default: debug prints counts only)")
	rootCmd.AddCommand(debugCmd)
}

func runDebug(c *cobra.Command, args []string) error {
	opts, err := readOptions(c)
	if err != nil {
		return err
	}
	file, _ := c.Flags().GetString("file")
	showWord, _ := c.Flags().GetBool("show-top-words")

	var res *scanResult
	if file != "" {
		res, err = scanOneFile(file, opts)
	} else {
		res, err = scan(opts)
	}
	if err != nil {
		return err
	}
	writeDebug(c.OutOrStdout(), res, opts, showWord)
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

func writeDebug(w io.Writer, res *scanResult, opts options, showWord bool) {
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

	result := res.Recap.Result()
	writeDebugRecap(w, result, opts, showWord)

	fmt.Fprintln(w, "\n== Slide readiness ==")
	for _, r := range slideReadiness(result) {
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

// writeDebugRecap prints the numbers behind each slide, so the owner can see
// what the slides will say and tune the Slop Index. Counts only; the most-used
// word is shown only on request.
func writeDebugRecap(w io.Writer, r stats.Result, opts options, showWord bool) {
	fmt.Fprintln(w, "\n== Recap (the numbers behind each slide) ==")

	fmt.Fprintf(w, "1 hours spent:       %.1f h\n", r.Hours)

	period := stats.PeriodDays(r.Year, time.Now().In(time.Local))
	fmt.Fprintf(w, "2 active days:       %d of %d days, %s prompts\n", r.ActiveDays, period, formatInt(r.Prompts))

	if r.FavoriteModel != "" {
		fmt.Fprintf(w, "3 favorite model:    %s (%.0f%% of usage)\n", r.FavoriteModel, r.ModelShare*100)
	} else {
		fmt.Fprintln(w, "3 favorite model:    none")
	}

	if r.TopLanguage != "" {
		fmt.Fprintf(w, "4 top language:      %s (%.0f%% of %s edits)\n", r.TopLanguage, r.LanguageShare*100, formatInt(r.LanguageEdits))
	} else {
		fmt.Fprintln(w, "4 top language:      none")
	}

	ml := water.Estimate(r.Prompts, opts.WaterPerPrompt)
	fmt.Fprintf(w, "5 water wasted:      %s at %v mL per prompt (%s)\n", water.Format(ml), opts.WaterPerPrompt, water.Comparison(ml))

	switch {
	case len(r.TopWords) == 0:
		fmt.Fprintln(w, "6 most-used words:   none")
	case showWord:
		parts := make([]string, len(r.TopWords))
		for i, tw := range r.TopWords {
			parts[i] = fmt.Sprintf("%q x%d", tw.Word, tw.Count)
		}
		fmt.Fprintf(w, "6 most-used words:   %s\n", strings.Join(parts, ", "))
	default:
		counts := make([]string, len(r.TopWords))
		for i, tw := range r.TopWords {
			counts[i] = strconv.Itoa(tw.Count)
		}
		fmt.Fprintf(w, "6 most-used words:   used %s times (add --show-top-words to see them)\n", strings.Join(counts, ", "))
	}

	if r.Sessions > 0 {
		fmt.Fprintf(w, "7 late-night:        %d of %d sessions start 00:00-04:59", r.LateNightSessions, r.Sessions)
	} else {
		fmt.Fprint(w, "7 late-night:        no sessions")
	}
	if r.BusiestHour >= 0 {
		fmt.Fprintf(w, ", busiest hour %02d:00", r.BusiestHour)
	}
	fmt.Fprintln(w)

	fmt.Fprintf(w, "8 other stats:       %d apologies, %d thank-yous, %d ALL CAPS, longest streak %d days\n",
		r.Apologies, r.Thanks, r.AllCaps, r.LongestStreak)

	slop := stats.DefaultSlopConfig().Score(r, period)
	fmt.Fprintf(w, "9 slop index:        %d / 100, %q\n", slop.Score, slop.Title)
	for _, c := range slop.Components {
		fmt.Fprintf(w, "    %-40s fills %3.0f%% -> +%.1f\n", c.Text, c.Fill*100, c.Points)
	}
}

type slideCheck struct {
	Status string // ok or MISS
	Slide  string
	Note   string
}

// slideReadiness answers one question: do the logs contain what each slide
// needs? It only looks at counters, so it is safe to print.
func slideReadiness(r stats.Result) []slideCheck {
	check := func(ok bool, slide, found, missing string) slideCheck {
		if ok {
			return slideCheck{"ok", slide, found}
		}
		return slideCheck{"MISS", slide, missing}
	}
	return []slideCheck{
		check(r.Hours > 0, "1 Hours spent with AI", "timestamps and sessions found", "no timestamps or sessions in this year"),
		check(r.ActiveDays > 0, "2 Your activity this year", "prompt timestamps found", "no dated prompts in this year"),
		check(r.FavoriteModel != "", "3 Your favorite model", "model names found", "no model names found"),
		check(r.LanguageEdits > 0, "4 Your top programming language",
			fmt.Sprintf("%s edits to programming-language files found", formatInt(r.LanguageEdits)), "no edits to programming-language files found"),
		check(r.Prompts > 0, "5 Estimated water wasted", "prompt count found", "no prompts found"),
		check(len(r.TopWords) > 0, "6 Your most-used words", fmt.Sprintf("%d usable word(s) found", len(r.TopWords)), "no usable word found"),
		check(r.Sessions > 0 && r.BusiestHour >= 0, "7 Late-night coding sessions", "sessions and prompt hours found", "no sessions with prompts"),
		check(r.Prompts > 0 && r.Assistants > 0, "8 Other stats", "prompts and assistant messages found", "prompts or assistant messages missing"),
		check(r.Prompts > 0, "9 Your Slop Index", "all four ingredients can be computed", "no prompts, nothing to score"),
	}
}
