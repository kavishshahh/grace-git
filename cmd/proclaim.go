package cmd

import "github.com/spf13/cobra"

func proclaimCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "proclaim <message>",
		Short: "Seal a new decree in the royal archives.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGit("commit", "-m", args[0])
		},
	}
}
