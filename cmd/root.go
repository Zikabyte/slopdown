package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "slopdown",
	Short:   "Your year with AI coding agents, as a slideshow",
	Version: "0.0.1-dev",
	// A bad flag value is a typo, not a reason to print the whole help again.
	SilenceUsage: true,
	RunE: func(c *cobra.Command, args []string) error {
		if _, err := readOptions(c); err != nil {
			return err
		}
		fmt.Println("slopdown: slides coming soon")
		return nil
	},
}

func init() {
	addPersistentFlags(rootCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
