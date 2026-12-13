package cmd

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/zikabyte/slopdown/internal/demo"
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

	var res stats.Result
	if useDemo {
		res = demo.Result(opts.Year)
	} else {
		scanned, err := scan(opts)
		if err != nil {
			return err
		}
		res = scanned.Recap.Result()
		if res.Prompts == 0 {
			return fmt.Errorf("no prompts from %d found in your logs. Run `slopdown doctor` to see where I looked, or try `slopdown --demo`", opts.Year)
		}
	}

	period := stats.PeriodDays(res.Year, time.Now().In(time.Local))
	data := ui.NewData(res, stats.DefaultSlopConfig(), opts.WaterPerPrompt, period)
	return ui.Run(data, ui.Options{NoAnimation: noAnim})
}

// isTerminal tells a console from a pipe without another dependency.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
