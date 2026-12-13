//go:build debug

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/zikabyte/slopdown/internal/stats"
	"github.com/zikabyte/slopdown/internal/ui"
)

// debugLogosCmd prints every language logo, so they can be audited by eye.
var debugLogosCmd = &cobra.Command{
	Use:   "logos",
	Short: "Print all language logos (debug builds only)",
	Args:  cobra.NoArgs,
	RunE:  runDebugLogos,
}

func init() {
	f := debugLogosCmd.Flags()
	f.Int("width", 120, "width of the sheet in cells")
	f.Bool("plain", false, "strip colors so only characters remain")
	f.String("lang", "", "show only this language, for example Python")
	f.Bool("keys", false, "dump each logo's pixels as color keys instead of drawing it")
	debugCmd.AddCommand(debugLogosCmd)
}

func runDebugLogos(c *cobra.Command, args []string) error {
	w, _ := c.Flags().GetInt("width")
	plain, _ := c.Flags().GetBool("plain")
	only, _ := c.Flags().GetString("lang")

	langs := stats.Languages()
	if only != "" {
		found := false
		for _, l := range langs {
			if l == only {
				langs, found = []string{l}, true
				break
			}
		}
		if !found {
			return fmt.Errorf("unknown language %q. Try one from `slopdown debug logos`", only)
		}
	}
	if keys, _ := c.Flags().GetBool("keys"); keys {
		for _, l := range langs {
			fmt.Fprintf(c.OutOrStdout(), "%s\n%s\n\n", l, ui.LogoKeys(l))
		}
		return nil
	}
	out := ui.LogoSheet(langs, w)
	if plain {
		out = ui.Plain(out)
	}
	fmt.Fprintln(c.OutOrStdout(), out)
	return nil
}
