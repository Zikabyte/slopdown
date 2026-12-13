package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zikabyte/slopdown/internal/discover"
	"github.com/zikabyte/slopdown/internal/water"
)

const agentAll = "all"

// addPersistentFlags adds the flags every command shares.
func addPersistentFlags(c *cobra.Command) {
	f := c.PersistentFlags()
	f.Int("year", time.Now().Year(), "year to look at")
	f.String("agent", agentAll, "which agent's logs to read: claude, codex or all")
	f.Float64("water-per-prompt", water.DefaultMLPerPrompt, "millilitres of water counted per prompt (estimate, not science)")
}

// options are the validated values of the shared flags.
type options struct {
	Year           int
	Agent          string   // as typed: claude, codex or all
	Agents         []string // resolved list of agents to look for
	WaterPerPrompt float64  // millilitres per prompt
}

func readOptions(c *cobra.Command) (options, error) {
	year, err := c.Flags().GetInt("year")
	if err != nil {
		return options{}, fmt.Errorf("read --year: %w", err)
	}
	agent, err := c.Flags().GetString("agent")
	if err != nil {
		return options{}, fmt.Errorf("read --agent: %w", err)
	}
	ml, err := c.Flags().GetFloat64("water-per-prompt")
	if err != nil {
		return options{}, fmt.Errorf("read --water-per-prompt: %w", err)
	}
	return buildOptions(year, agent, ml)
}

func buildOptions(year int, agent string, waterPerPrompt float64) (options, error) {
	if year < 2000 {
		return options{}, fmt.Errorf("--year %d is before AI wrote any code. Try 2000 or later", year)
	}
	if !(waterPerPrompt > 0) { // also rejects NaN
		return options{}, fmt.Errorf("--water-per-prompt %v must be above 0. Zero water would be a very boring recap", waterPerPrompt)
	}
	agent = strings.ToLower(strings.TrimSpace(agent))
	opts := options{Year: year, Agent: agent, WaterPerPrompt: waterPerPrompt}
	switch agent {
	case agentAll:
		opts.Agents = discover.Agents
	case discover.Claude, discover.Codex:
		opts.Agents = []string{agent}
	default:
		return options{}, fmt.Errorf("unknown --agent %q: pick claude, codex or all", agent)
	}
	return opts, nil
}
