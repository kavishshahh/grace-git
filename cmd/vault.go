package cmd

import "github.com/spf13/cobra"

func vaultCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "vault",
		Short: "Place current changes into the royal vault.",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGit("stash", args...)
		},
	}
}
