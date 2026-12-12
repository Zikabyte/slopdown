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
	RunE: func(c *cobra.Command, args []string) error {
		fmt.Println("slopdown: slides coming soon")
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}