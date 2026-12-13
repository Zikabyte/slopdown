package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zikabyte/slopdown/internal/card"
)

const formatAll = "all"

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Save the share card as a PNG",
	Long: "Save the share card as a PNG in the current folder, one file per platform:\n" +
		"slopdown-<year>-instagram.png, slopdown-<year>-linkedin.png and slopdown-<year>-x.png.\n" +
		"The card shows numbers only, never anything you typed.",
	Args: cobra.NoArgs,
	RunE: runExport,
}

func init() {
	addExportFlags(exportCmd)
	rootCmd.AddCommand(exportCmd)
}

func addExportFlags(c *cobra.Command) {
	c.Flags().String("format", formatAll, "which card to save: "+strings.Join(card.IDs(), ", ")+" or all")
	c.Flags().Bool("demo", false, "use built-in sample data instead of reading your logs")
}

func runExport(c *cobra.Command, args []string) error {
	opts, err := readOptions(c)
	if err != nil {
		return err
	}
	formatFlag, _ := c.Flags().GetString("format")
	formats, err := parseFormats(formatFlag)
	if err != nil {
		return err
	}
	useDemo, _ := c.Flags().GetBool("demo")

	data, err := loadData(opts, useDemo)
	if err != nil {
		return err
	}
	for _, f := range formats {
		name, err := card.Save(".", cardInput(data), f)
		if err != nil {
			return fmt.Errorf("save the %s card: %w", f.Name, err)
		}
		fmt.Fprintf(c.OutOrStdout(), "saved %s (%dx%d)\n", name, f.W, f.H)
	}
	return nil
}

// parseFormats turns the --format value into the cards to save.
func parseFormats(v string) ([]card.Format, error) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == formatAll {
		return card.Formats, nil
	}
	if f, ok := card.ByID(v); ok {
		return []card.Format{f}, nil
	}
	return nil, fmt.Errorf("unknown --format %q: pick %s or %s", v, strings.Join(card.IDs(), ", "), formatAll)
}
