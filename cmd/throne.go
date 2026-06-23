package cmd

import "github.com/spf13/cobra"

func throneCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "throne <branch>",
		Short: "Preside over a different branch.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGit("checkout", args[0])
		},
	}
}
