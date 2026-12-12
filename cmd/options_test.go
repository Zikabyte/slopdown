package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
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
