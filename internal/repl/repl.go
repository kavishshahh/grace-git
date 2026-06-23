package repl

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/chzyer/readline"
	"github.com/kavishshahh/grace-git/internal/output"
	"github.com/spf13/cobra"
)

func Start(root *cobra.Command) error {
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "> ",
		HistoryFile:     historyFile(),
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		return err
	}
	defer rl.Close()

	fmt.Println("👑 Welcome back, Your Majesty.")
	fmt.Println()
	fmt.Println("The Royal Court awaits your command.")
	fmt.Println()

	for {
		line, err := rl.Readline()
		if err == readline.ErrInterrupt {
			if strings.TrimSpace(line) == "" {
				fmt.Println()
				return nil
			}
			continue
		}
		if err == io.EOF {
			fmt.Println()
			return nil
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if line == "exit" || line == "quit" {
			fmt.Println("👑 The Royal Court stands adjourned.")
			return nil
		}

		args, err := splitArgs(line)
		if err != nil {
			fmt.Printf("⚠️  The scribes could not parse that command: %v\n", err)
			continue
		}

		cmd := cloneRoot(root)
		cmd.SetArgs(args)
		if err := cmd.Execute(); err != nil {
			var narrated output.NarratedError
			if !errors.As(err, &narrated) {
				fmt.Println(output.NarrateError(err))
			}
		}
	}
}

func cloneRoot(root *cobra.Command) *cobra.Command {
	copied := *root
	copied.SetIn(root.InOrStdin())
	copied.SetOut(root.OutOrStdout())
	copied.SetErr(root.ErrOrStderr())
	copied.SilenceUsage = true
	copied.SilenceErrors = true
	return &copied
}

func historyFile() string {
	return ".grace_history"
}

func splitArgs(input string) ([]string, error) {
	var args []string
	var current strings.Builder
	var quote rune
	escaped := false

	for _, r := range input {
		switch {
		case escaped:
			current.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				current.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
		case r == ' ' || r == '\t':
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}

	if escaped {
		current.WriteRune('\\')
	}
	if quote != 0 {
		return nil, fmt.Errorf("unclosed quote")
	}
	if current.Len() > 0 {
		args = append(args, current.String())
	}
	return args, nil
}
