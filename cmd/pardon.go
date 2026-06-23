package cmd

import "github.com/spf13/cobra"

func pardonCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "pardon <revision>",
		Short: "Pardon a decree by reverting it.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGit("revert", args[0])
		},
	}
}
