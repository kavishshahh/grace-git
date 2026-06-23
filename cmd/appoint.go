package cmd

import "github.com/spf13/cobra"

func appointCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "appoint <branch>",
		Short: "Appoint a new branch to the realm.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGit("checkout", "-b", args[0])
		},
	}
}
