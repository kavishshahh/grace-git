package cmd

import "github.com/spf13/cobra"

func restoreCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "restore",
		Short: "Restore changes from the royal vault.",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			gitArgs := append([]string{"pop"}, args...)
			return runGit("stash", gitArgs...)
		},
	}
}
