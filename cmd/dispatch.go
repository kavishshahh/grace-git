package cmd

import "github.com/spf13/cobra"

func dispatchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "dispatch",
		Short: "Dispatch decrees to the distant kingdom.",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGit("push", args...)
		},
	}
}
