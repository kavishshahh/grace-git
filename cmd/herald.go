package cmd

import "github.com/spf13/cobra"

func heraldCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "herald",
		Short: "Send heralds to fetch news from distant kingdoms.",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGit("fetch", args...)
		},
	}
}
