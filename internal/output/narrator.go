package output

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/kavishshahh/grace-git/internal/git"
	"github.com/kavishshahh/grace-git/internal/royal"
)

type NarratedError struct {
	Err error
}

func (e NarratedError) Error() string {
	return e.Err.Error()
}

func (e NarratedError) Unwrap() error {
	return e.Err
}

func Narrate(command string, result git.Result, err error) string {
	if err != nil {
		return NarrateGitError(command, result, err)
	}

	switch command {
	case "status":
		return narrateStatus(result.Stdout)
	case "commit":
		return royal.CommitSealed + "\n" + optionalGitDetails(result)
	case "push":
		return royal.PushDispatched + "\n" + optionalGitDetails(result)
	case "pull":
		return royal.PullSummoned + "\n" + optionalGitDetails(result)
	case "fetch":
		return royal.FetchReturned + "\n" + optionalGitDetails(result)
	case "checkout":
		return narrateCheckout(result)
	case "merge":
		return royal.MergeUnited + "\n" + optionalGitDetails(result)
	case "log":
		return royal.ChroniclesOpened + "\n\n" + strings.TrimSpace(result.Stdout) + "\n"
	case "stash":
		return narrateStash(result)
	case "revert":
		return royal.PardonGranted + "\n" + optionalGitDetails(result)
	case "tag":
		return royal.DecreeMarked + "\n" + optionalGitDetails(result)
	default:
		return optionalGitDetails(result)
	}
}

func NarrateError(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprintf("⚠️  A royal complication has arisen: %v", err)
}

func NarrateGitError(command string, result git.Result, err error) string {
	text := strings.TrimSpace(result.Stderr + "\n" + result.Stdout)
	lower := strings.ToLower(text)

	switch {
	case strings.Contains(lower, "merge conflict") || strings.Contains(lower, "conflict"):
		return royal.MergeConflicts + "\n\n" + text + "\n"
	case strings.Contains(lower, "rejected") && command == "push":
		return royal.PushRejected + "\n\n" + text + "\n"
	case strings.Contains(lower, "nothing to commit"):
		return royal.NothingToCommit + "\n\n" + text + "\n"
	case strings.Contains(lower, "detached head"):
		return royal.DetachedHead + "\n\n" + text + "\n"
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && text != "" {
		return fmt.Sprintf("⚠️  The royal command faltered.\n\n%s\n", text)
	}

	return NarrateError(err) + "\n"
}

func narrateStatus(stdout string) string {
	if strings.Contains(stdout, "working tree clean") {
		return royal.KingdomClean + "\n"
	}
	return royal.KingdomNeedsAttention + "\n\n" + strings.TrimSpace(stdout) + "\n"
}

func narrateCheckout(result git.Result) string {
	details := strings.TrimSpace(result.Stdout + "\n" + result.Stderr)
	branch := branchFromCheckoutDetails(details)
	if branch != "" {
		return fmt.Sprintf(royal.ThroneChanged, branch) + "\n" + optionalGitDetails(result)
	}
	return royal.ThroneChangedUnknown + "\n" + optionalGitDetails(result)
}

func narrateStash(result git.Result) string {
	args := strings.Join(result.Args, " ")
	if strings.HasPrefix(args, "pop") {
		return royal.VaultRestored + "\n" + optionalGitDetails(result)
	}
	return royal.VaultSealed + "\n" + optionalGitDetails(result)
}

func branchFromCheckoutDetails(details string) string {
	markers := []string{
		"Switched to branch '",
		"Already on '",
		"Switched to a new branch '",
	}
	for _, marker := range markers {
		if strings.Contains(details, marker) {
			after := strings.SplitN(details, marker, 2)[1]
			return strings.SplitN(after, "'", 2)[0]
		}
	}
	return ""
}

func optionalGitDetails(result git.Result) string {
	text := strings.TrimSpace(result.Stdout + "\n" + result.Stderr)
	if text == "" {
		return ""
	}
	return "\n" + text + "\n"
}
