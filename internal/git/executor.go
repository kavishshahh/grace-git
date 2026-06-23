package git

import (
	"bytes"
	"os/exec"
)

type Result struct {
	Command string
	Args    []string
	Stdout  string
	Stderr  string
}

func Run(command string, args ...string) (Result, error) {
	gitArgs := append([]string{command}, args...)
	cmd := exec.Command("git", gitArgs...)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	return Result{
		Command: command,
		Args:    args,
		Stdout:  stdout.String(),
		Stderr:  stderr.String(),
	}, err
}
