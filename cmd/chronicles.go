package cmd

import "github.com/spf13/cobra"

func chroniclesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "chronicles",
		Short: "Read the royal chronicles.",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				args = []string{"--oneline", "--decorate", "--graph", "-n", "20"}
			}
			return runGit("log", args...)
		},
	}
}
