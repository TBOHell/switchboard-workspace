package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/TBOHell/switchboard-workspace/internal/core"
	"github.com/TBOHell/switchboard-workspace/internal/healthipc"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// ownerRunSnapshotLimits bounds the snapshot Core takes of a target before
// a run, to find what the run changed. A larger target is refused. These
// values are interim; see docs/open-questions.md.
var ownerRunSnapshotLimits = staging.SnapshotLimits{MaxEntries: 100000, MaxBytes: 1 << 30}

// setOwnerRuns lets the owner start runs with `sb run` when sessions are
// ready and the target registry and run records are open. Otherwise
// run.start is refused with the reason.
func setOwnerRuns(server *healthipc.Server, sessions core.Sessions, targets *core.Targets, runs core.RunStore, blockedReason string) {
	if sessions.Blocked() || targets == nil || runs == nil {
		server.SetRunUnavailable("agent sessions are blocked: " + blockedReason)
		return
	}
	owner, err := core.NewOwnerRuns(sessions, fmt.Sprintf("uid:%d", os.Getuid()), targets, ownerRunSnapshotLimits, runs)
	if err != nil {
		server.SetRunUnavailable(err.Error())
		return
	}
	server.SetRun(ownerRunFunc(owner))
}

func ownerRunFunc(owner *core.OwnerRuns) healthipc.RunFunc {
	return func(ctx context.Context, req healthipc.RunRequest, stdout, stderr io.Writer) (healthipc.RunResult, error) {
		res, err := owner.Run(ctx, core.OwnerRunRequest{Key: req.Key, Project: req.Project, Target: req.Target,
			Profile: req.Profile, Command: req.Command, Stdout: stdout, Stderr: stderr})
		return healthipc.RunResult{RunID: res.RunID, SessionID: res.SessionID, GrantID: res.GrantID, Started: res.Started,
			ExitCode: res.ExitCode, Signal: res.Signal, Enforcement: res.Enforcement, Reasons: res.Reasons,
			DiskBreach: res.DiskBreach, Changes: res.Changes}, err
	}
}

// parseRunArgs reads `<project> <target> --profile <name> -- <command>
// [args...]`. The order is fixed so nothing after `--` is read as an option.
func parseRunArgs(args []string) (healthipc.RunRequest, error) {
	if len(args) < 6 || args[2] != "--profile" || args[4] != "--" {
		return healthipc.RunRequest{}, errors.New("sb run needs <project> <target> --profile <name> -- <command>")
	}
	for _, a := range args[:4] {
		if a == "" {
			return healthipc.RunRequest{}, errors.New("sb run: project, target and profile cannot be empty")
		}
	}
	if args[5] == "" {
		return healthipc.RunRequest{}, errors.New("sb run: the command cannot be empty")
	}
	return healthipc.RunRequest{Project: args[0], Target: args[1], Profile: args[3],
		Command: append([]string(nil), args[5:]...)}, nil
}

// runCommand asks Core to run the command. Typing it is the approval for
// this one run. The command's output is copied as it arrives; a summary
// goes to stderr afterwards. The exit code is the command's own, 128 plus
// the signal if a signal ended it, or 1 if the run failed.
func runCommand(ctx context.Context, socket string, req healthipc.RunRequest, stdout, stderr io.Writer) int {
	res, err := healthipc.Run(ctx, socket, req, stdout, stderr)
	if errors.Is(err, context.Canceled) && ctx.Err() != nil {
		fmt.Fprintln(stderr, "switchboard: interrupted; Core is stopping the run and keeps its record")
		return 130
	}
	printRunSummary(stderr, res)
	if err != nil {
		return fatal(stderr, fmt.Errorf("run %s/%s: %w", req.Project, req.Target, err))
	}
	if res.Signal > 0 {
		return 128 + res.Signal
	}
	return res.ExitCode
}

func printRunSummary(w io.Writer, res healthipc.RunResult) {
	if res.RunID == "" {
		return
	}
	end := fmt.Sprintf("exit code %d", res.ExitCode)
	switch {
	case !res.Started:
		end = "the command did not start"
	case res.Signal > 0:
		end = fmt.Sprintf("ended by signal %d", res.Signal)
	}
	fmt.Fprintf(w, "switchboard: run %s: %s\n", res.RunID, end)
	enforcement := res.Enforcement
	if enforcement == "" {
		enforcement = "unknown"
	}
	if len(res.Reasons) > 0 {
		enforcement += " (" + strings.Join(res.Reasons, "; ") + ")"
	}
	fmt.Fprintf(w, "switchboard: sandbox: %s\n", enforcement)
	if res.DiskBreach != "" {
		fmt.Fprintf(w, "switchboard: disk limit reached: %s\n", res.DiskBreach)
	}
	if res.Changes != "" {
		fmt.Fprintf(w, "switchboard: changes kept for review in %s (not applied)\n", res.Changes)
	}
}
