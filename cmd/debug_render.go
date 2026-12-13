//go:build debug

package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/zikabyte/slopdown/internal/demo"
	"github.com/zikabyte/slopdown/internal/stats"
	"github.com/zikabyte/slopdown/internal/ui"
)

// debugRenderCmd prints one slide frame as text, so layouts can be reviewed
// without an interactive terminal. It always uses the built-in sample data,
// so no real log content can end up in a pasted frame.
var debugRenderCmd = &cobra.Command{
	Use:   "render",
	Short: "Print one slide frame of the sample data (debug builds only)",
	Args:  cobra.NoArgs,
	RunE:  runDebugRender,
}

func init() {
	f := debugRenderCmd.Flags()
	f.Int("slide", 1, "slide number, starting at 1")
	f.Int("width", 80, "frame width in cells")
	f.Int("height", 24, "frame height in cells")
	f.Float64("t", 1, "animation progress from 0 to 1")
	f.Bool("plain", false, "strip colors so only characters remain")
	debugCmd.AddCommand(debugRenderCmd)
}

func runDebugRender(c *cobra.Command, args []string) error {
	opts, err := readOptions(c)
	if err != nil {
		return err
	}
	n, _ := c.Flags().GetInt("slide")
	w, _ := c.Flags().GetInt("width")
	h, _ := c.Flags().GetInt("height")
	t, _ := c.Flags().GetFloat64("t")
	plain, _ := c.Flags().GetBool("plain")

	slides := ui.Deck()
	if n < 1 || n > len(slides) {
		return fmt.Errorf("--slide %d: there are %d slides", n, len(slides))
	}
	res := demo.Result(opts.Year)
	data := ui.NewData(res, stats.DefaultSlopConfig(), opts.WaterPerPrompt, stats.PeriodDays(res.Year, time.Now()))
	data.Demo = true
	data.Agents = demoAgents(res)
	out := ui.RenderFrame(slides, data, n-1, w, h, t)
	if plain {
		out = ui.Plain(out)
	}
	fmt.Fprintln(c.OutOrStdout(), out)
	return nil
}
