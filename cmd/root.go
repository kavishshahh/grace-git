package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/kavishshahh/grace-git/internal/git"
	"github.com/kavishshahh/grace-git/internal/output"
	"github.com/kavishshahh/grace-git/internal/repl"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "grace",
	Short: "Turn Git into a royal language.",
	Long:  "Grace transforms familiar Git operations into a polished royal command language.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return repl.Start(cmd)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		var narrated output.NarratedError
		if !errors.As(err, &narrated) {
			fmt.Fprintln(os.Stderr, output.NarrateError(err))
		}
		os.Exit(1)
	}
}

func init() {
	rootCmd.SilenceUsage = true
	rootCmd.SilenceErrors = true

	rootCmd.AddCommand(
		inspectCmd(),
		proclaimCmd(),
		dispatchCmd(),
		summonCmd(),
		heraldCmd(),
		throneCmd(),
		appointCmd(),
		uniteCmd(),
		chroniclesCmd(),
		vaultCmd(),
		restoreCmd(),
		pardonCmd(),
		decreeCmd(),
	)
}

func runGit(command string, args ...string) error {
	result, err := git.Run(command, args...)
	fmt.Print(output.Narrate(command, result, err))
	if err != nil {
		return output.NarratedError{Err: err}
	}
	return err
}
