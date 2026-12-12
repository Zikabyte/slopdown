package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zikabyte/slopdown/internal/discover"
)

const agentAll = "all"

// addPersistentFlags adds the flags every command shares.
func addPersistentFlags(c *cobra.Command) {
	f := c.PersistentFlags()
	f.Int("year", time.Now().Year(), "year to look at")
	f.String("agent", agentAll, "which agent's logs to read: claude, codex or all")
}

// options are the validated values of the shared flags.
type options struct {
	Year   int
	Agent  string   // as typed: claude, codex or all
	Agents []string // resolved list of agents to look for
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
	return buildOptions(year, agent)
}

func buildOptions(year int, agent string) (options, error) {
	if year < 2000 {
		return options{}, fmt.Errorf("--year %d is before AI wrote any code. Try 2000 or later", year)
	}
	agent = strings.ToLower(strings.TrimSpace(agent))
	opts := options{Year: year, Agent: agent}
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
