package cmd

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/zikabyte/slopdown/internal/card"
	"github.com/zikabyte/slopdown/internal/demo"
	"github.com/zikabyte/slopdown/internal/discover"
	"github.com/zikabyte/slopdown/internal/stats"
	"github.com/zikabyte/slopdown/internal/ui"
)

// addSlideFlags adds the flags only the slideshow uses.
func addSlideFlags(c *cobra.Command) {
	f := c.Flags()
	f.Bool("demo", false, "show built-in sample data instead of reading your logs")
	f.Bool("no-animation", false, "skip the entrance animations and show every slide finished")
}

// runSlides is the default command: read the logs, then show the recap.
func runSlides(c *cobra.Command, args []string) error {
	opts, err := readOptions(c)
	if err != nil {
		return err
	}
	useDemo, _ := c.Flags().GetBool("demo")
	noAnim, _ := c.Flags().GetBool("no-animation")

	if !isTerminal(os.Stdout) {
		return errors.New("slopdown draws slides, so it needs a real terminal. Run it without a pipe or redirect")
	}

	data, err := loadData(opts, useDemo)
	if err != nil {
		return err
	}
	// The share keys on the closing slide save a card next to where you ran
	// slopdown.
	save := func(f card.Format) (string, error) {
		return card.Save(".", cardInput(data), f)
	}
	return ui.Run(data, ui.Options{NoAnimation: noAnim, Export: save})
}

// loadData reads the logs (or builds the sample) and works out everything
// the slides and the share card show.
func loadData(opts options, useDemo bool) (ui.Data, error) {
	var res stats.Result
	var agents []ui.AgentStatus
	if useDemo {
		res = demo.Result(opts.Year)
		agents = demoAgents(res)
	} else {
		scanned, err := scan(opts)
		if err != nil {
			return ui.Data{}, err
		}
		res = scanned.Recap.Result()
		agents = agentStatuses(scanned, opts)
		if res.Prompts == 0 {
			return ui.Data{}, fmt.Errorf("no prompts from %d found in your logs. Run `slopdown doctor` to see where I looked, or try `slopdown --demo`", opts.Year)
		}
	}

	period := stats.PeriodDays(res, time.Now().In(time.Local))
	data := ui.NewData(res, stats.DefaultSlopConfig(), opts.WaterPerPrompt, period)
	data.Agents = agents
	data.Demo = useDemo
	return data, nil
}

// cardInput picks what the share card needs out of the slide data.
func cardInput(d ui.Data) card.Input {
	return card.Input{Result: d.Result, Slop: d.Slop, WaterML: d.WaterML, Demo: d.Demo}
}

// agentNames are the display names for the welcome checklist.
var agentNames = map[string]string{
	discover.Claude: "Claude Code",
	discover.Codex:  "Codex",
}

// agentStatuses lists the agents that were looked for with their prompt
// counts for the year. Zero prompts means "not found" on the checklist.
func agentStatuses(res *scanResult, opts options) []ui.AgentStatus {
	out := make([]ui.AgentStatus, 0, len(opts.Agents))
	for _, a := range opts.Agents {
		st := ui.AgentStatus{ID: a, Name: agentNames[a]}
		if s := res.Summary.ByAgent[a]; s != nil {
			st.Prompts = s.Prompts
		}
		out = append(out, st)
	}
	return out
}

// demoAgents splits the sample prompts over the two agents, 70 to 30.
func demoAgents(r stats.Result) []ui.AgentStatus {
	claude := r.Prompts * 7 / 10
	return []ui.AgentStatus{
		{ID: discover.Claude, Name: agentNames[discover.Claude], Prompts: claude},
		{ID: discover.Codex, Name: agentNames[discover.Codex], Prompts: r.Prompts - claude},
	}
}

// isTerminal tells a console from a pipe without another dependency.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
