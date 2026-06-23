package cmd

import "github.com/spf13/cobra"

func decreeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "decree <tag>",
		Short: "Mark the realm with a royal decree tag.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGit("tag", args[0])
		},
	}
}
