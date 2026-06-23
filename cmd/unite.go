package cmd

import "github.com/spf13/cobra"

func uniteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unite <branch>",
		Short: "Unite another branch with the kingdom.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGit("merge", args[0])
		},
	}
}
