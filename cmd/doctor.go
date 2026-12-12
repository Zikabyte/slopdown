package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zikabyte/slopdown/internal/discover"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check which agent logs were found and how many sessions could be read",
	RunE:  runDoctor,
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}

func runDoctor(c *cobra.Command, args []string) error {
	opts, err := readOptions(c)
	if err != nil {
		return err
	}
	res, err := scan(opts)
	if err != nil {
		return err
	}
	writeDoctor(c.OutOrStdout(), res)
	return nil
}

// writeDoctor prints counts and folders only, never message text. Paths are
// shortened with "~" so the output is safe to paste into an issue.
func writeDoctor(w io.Writer, res *scanResult) {
	fmt.Fprintf(w, "slopdown doctor (looking at %d)\n", res.Year)

	anyFound := false
	for _, src := range res.Sources {
		fmt.Fprintln(w)
		if !src.Found {
			fmt.Fprintf(w, "[--] %s\n", agentLabel(src.Agent))
			fmt.Fprintln(w, "     not found. Looked in:")
			for _, d := range src.Dirs {
				fmt.Fprintf(w, "       %s\n", displayPath(res.Home, d))
			}
			continue
		}
		anyFound = true
		fmt.Fprintf(w, "[ok] %s\n", agentLabel(src.Agent))
		for i, d := range src.Roots {
			label := ""
			if i == 0 {
				label = "folder:"
			}
			fmt.Fprintf(w, "     %-9s %s\n", label, displayPath(res.Home, d))
		}
		writeDoctorFiles(w, res, src)
	}

	fmt.Fprintln(w)
	total := res.Summary.TotalPrompts()
	switch {
	case !anyFound:
		fmt.Fprintln(w, "No agent logs found, so there is nothing to roast yet.")
	case total == 0:
		fmt.Fprintf(w, "Logs found, but no prompts in %d. Try --year %d?\n", res.Year, res.Year-1)
	default:
		fmt.Fprintf(w, "Total: %s in %d. Ready to roast.\n", count(total, "prompt"), res.Year)
	}
}

func writeDoctorFiles(w io.Writer, res *scanResult, src discover.Source) {
	var size int64
	var subagents, compressed int
	for _, f := range src.Files {
		size += f.Size
		if f.Subagent {
			subagents++
		}
		if f.Compressed {
			compressed++
		}
	}
	var notes []string
	if subagents > 0 {
		notes = append(notes, fmt.Sprintf("%d subagent", subagents))
	}
	if compressed > 0 {
		notes = append(notes, fmt.Sprintf("%d compressed", compressed))
	}
	files := fmt.Sprintf("%d", len(src.Files))
	if len(notes) > 0 {
		files += " (" + strings.Join(notes, ", ") + ")"
	}
	fmt.Fprintf(w, "     %-9s %s, %s\n", "files:", files, formatBytes(size))

	a := res.Summary.Agent(src.Agent)
	fmt.Fprintf(w, "     %-9s %s, %s, %s\n", fmt.Sprintf("in %d:", res.Year),
		count(a.Sessions(), "session"), count(a.Prompts, "prompt"), count(a.Assistants, "response"))

	var unreadable, skipped int
	for _, fr := range res.resultsFor(src.Agent) {
		if fr.Err != nil {
			unreadable++
		}
		skipped += fr.Skipped
	}
	if unreadable > 0 {
		fmt.Fprintf(w, "     warning:  %d file(s) could not be read\n", unreadable)
	}
	if skipped > 0 {
		fmt.Fprintf(w, "     warning:  %d line(s) skipped (not valid JSON)\n", skipped)
	}
	if a.Undated > 0 {
		fmt.Fprintf(w, "     warning:  %d message(s) have no timestamp and were left out\n", a.Undated)
	}
}
