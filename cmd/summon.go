package cmd

import "github.com/spf13/cobra"

func summonCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "summon",
		Short: "Summon the latest chronicles from afar.",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGit("pull", args...)
		},
	}
}
