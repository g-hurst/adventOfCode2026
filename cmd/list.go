package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hurstg02/adventOfCode2026/internal/input"
	"github.com/hurstg02/adventOfCode2026/internal/solution"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List registered days and whether their inputs are present",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		days := solution.Days()
		if len(days) == 0 {
			fmt.Fprintln(out, "no days registered")
			return nil
		}
		for _, d := range days {
			fmt.Fprintf(out, "day %2d  (input: %s, example: %s)\n",
				d, presence(input.Exists(d, false)), presence(input.Exists(d, true)))
		}
		return nil
	},
}

func presence(ok bool) string {
	if ok {
		return "present"
	}
	return "missing"
}

func init() { rootCmd.AddCommand(listCmd) }
