package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/zikabyte/slopdown/internal/water"
)

func TestReadOptions(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantYear   int
		wantAgents string
		wantErr    string
	}{
		{"defaults", nil, -1, "claude,codex", ""},
		{"year and agent", []string{"--year", "2025", "--agent", "codex"}, 2025, "codex", ""},
		{"agent is case-insensitive", []string{"--agent", "Claude"}, -1, "claude", ""},
		{"unknown agent", []string{"--agent", "gemini"}, 0, "", "unknown --agent"},
		{"year too old", []string{"--year", "1999"}, 0, "", "before AI"},
		{"year not a number", []string{"--year", "abc"}, 0, "", "invalid argument"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := &cobra.Command{Use: "x", SilenceUsage: true, SilenceErrors: true}
			addPersistentFlags(c)
			var got options
			var readErr error
			c.RunE = func(c *cobra.Command, _ []string) error {
				got, readErr = readOptions(c)
				return readErr
			}
			c.SetArgs(tc.args)
			err := c.Execute()

			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantYear != -1 && got.Year != tc.wantYear {
				t.Errorf("year = %d, want %d", got.Year, tc.wantYear)
			}
			if joined := strings.Join(got.Agents, ","); joined != tc.wantAgents {
				t.Errorf("agents = %q, want %q", joined, tc.wantAgents)
			}
		})
	}
}

func TestReadOptionsWaterPerPrompt(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    float64
		wantErr string
	}{
		{"default is the agent estimate", nil, water.DefaultMLPerPrompt, ""},
		{"override", []string{"--water-per-prompt", "50"}, 50, ""},
		{"fraction", []string{"--water-per-prompt", "0.5"}, 0.5, ""},
		{"zero is refused", []string{"--water-per-prompt", "0"}, 0, "must be above 0"},
		{"negative is refused", []string{"--water-per-prompt", "-3"}, 0, "must be above 0"},
		{"not a number", []string{"--water-per-prompt", "lots"}, 0, "invalid argument"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := &cobra.Command{Use: "x", SilenceUsage: true, SilenceErrors: true}
			addPersistentFlags(c)
			var got options
			c.RunE = func(c *cobra.Command, _ []string) error {
				var err error
				got, err = readOptions(c)
				return err
			}
			c.SetArgs(tc.args)
			err := c.Execute()
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.WaterPerPrompt != tc.want {
				t.Errorf("WaterPerPrompt = %v, want %v", got.WaterPerPrompt, tc.want)
			}
		})
	}
}
