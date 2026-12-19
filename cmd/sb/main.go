package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/core"
	"github.com/TBOHell/switchboard-workspace/internal/healthipc"
	"github.com/TBOHell/switchboard-workspace/internal/home"
	"github.com/TBOHell/switchboard-workspace/internal/instance"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run dispatches one command. Only commands that initialise the home ("check"
// and "serve") call home.Ensure; "status" and "target" never create
// directories or change permissions themselves; a target is added by Core.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	command := args[0]
	switch {
	case command == "target" && targetArgsOK(args[1:]):
	case command == "run":
	case command == "review" && len(args) == 2:
	case command == "apply" && len(args) == 3:
	case len(args) == 1 && (command == "check" || command == "serve" || command == "status"):
	default:
		usage(stderr)
		return 2
	}
	root, err := home.Resolve()
	if err != nil {
		return fatal(stderr, err)
	}
	if command == "target" {
		if err := home.Inspect(root); err != nil {
			return fatal(stderr, err)
		}
		return targetCommand(filepath.Join(root, "runtime", "core.sock"), args[1:], stdout, stderr)
	}
	if command == "review" || command == "apply" {
		if err := home.Inspect(root); err != nil {
			return fatal(stderr, err)
		}
		socket := filepath.Join(root, "runtime", "core.sock")
		if command == "review" {
			return reviewCommand(socket, args[1], stdout, stderr)
		}
		return applyCommand(socket, args[1], args[2], stdout, stderr)
	}
	if command == "run" {
		req, err := parseRunArgs(args[1:])
		if err != nil {
			fmt.Fprintln(stderr, "switchboard:", err)
			usage(stderr)
			return 2
		}
		if err := home.Inspect(root); err != nil {
			return fatal(stderr, err)
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return runCommand(ctx, filepath.Join(root, "runtime", "core.sock"), req, stdout, stderr)
	}
	if command == "status" {
		if err := home.Inspect(root); err != nil {
			return fatal(stderr, err)
		}
		resp, err := healthipc.Check(filepath.Join(root, "runtime", "core.sock"))
		if err != nil {
			return fatal(stderr, fmt.Errorf("Core unavailable: %w", err))
		}
		printStatus(stdout, resp)
		return 0
	}
	if err := home.Ensure(root); err != nil {
		return fatal(stderr, err)
	}
	if command == "check" {
		n, err := core.CheckProjectManifests(filepath.Join(root, "projects"))
		if err != nil {
			return fatal(stderr, err)
		}
		fmt.Fprintf(stdout, "Project manifests validated: %d\n", n)
		fmt.Fprintf(stdout, "Switchboard Core home: %s\nStatus: ready (M0 foundation only)\nNetwork: not used\n", root)
		return 0
	}
	if err := serve(root, stdout); err != nil {
		return fatal(stderr, err)
	}
	return 0
}

func serve(root string, stdout io.Writer) error {
	lock, err := instance.Acquire(filepath.Join(root, "runtime", "core.lock"))
	if err != nil {
		return err
	}
	defer lock.Close()
	socketPath := filepath.Join(root, "runtime", "core.sock")
	if err := healthipc.RemoveStaleSocket(socketPath); err != nil {
		return err
	}
	server, err := healthipc.Listen(socketPath)
	if err != nil {
		return err
	}
	defer server.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Agent sessions are prepared after the instance lock is held, so only
	// one Core recovers sandbox scopes. A failure blocks sessions only.
	// Registered targets are restored and admitted one by one after this,
	// so one bad target folder cannot block every session.
	sessions := core.StartSessions(ctx, root, nil, func(r core.Recovered) {
		fmt.Fprintf(stdout, "Recovered sandbox scope %s: %s\n", r.Unit, r.Action)
	})
	// Runs left unfinished by a Core that stopped are marked abandoned and
	// their changes kept; nothing is deleted. A store or reconcile failure
	// blocks sessions.
	runs, err := core.OpenFileRunStore(filepath.Join(root, "staging", "runs"))
	if err != nil {
		sessions.Block(fmt.Errorf("run records: %w", err))
	} else {
		_ = sessions.Reconcile(runs, time.Now, func(r core.RunRecovery) {
			if r.RunID == "" {
				fmt.Fprintf(stdout, "Session folder %s: %s\n", r.FolderID, r.Recovery)
				return
			}
			fmt.Fprintf(stdout, "Run %s (session %s): %s\n", r.RunID, r.SessionID, r.Recovery)
		})
	}
	// Registered project targets are restored from projects/<id>/targets.json.
	// A target whose folder fails its checks is reported unavailable and
	// kept on record; a registry that cannot be read blocks sessions.
	var targets *core.Targets
	if store, err := core.OpenFileTargetStore(filepath.Join(root, "projects")); err != nil {
		sessions.Block(fmt.Errorf("target registry: %w", err))
	} else if targets, err = core.OpenTargets(sessions.AdmitOriginal, store, time.Now); err != nil {
		sessions.Block(fmt.Errorf("target registry: %w", err))
	}
	sessionState, sessionReason := "ready", ""
	if sessions.Blocked() {
		sessionState, sessionReason = "blocked", "reason not recorded"
		if sessions.Err != nil {
			sessionReason = sessions.Err.Error()
		}
		fmt.Fprintf(stdout, "Agent sessions: blocked: %v\n", sessions.Err)
	} else {
		fmt.Fprintln(stdout, "Agent sessions: ready (work folder checked, sandbox canary passed)")
	}
	if targets != nil {
		for _, t := range targets.Status() {
			if t.State != core.TargetReady {
				fmt.Fprintf(stdout, "Target %s/%s unavailable: %s\n", t.ProjectID, t.TargetID, t.Reason)
			}
		}
	}
	server.SetStatus(func() healthipc.Status {
		return coreStatus(sessionState, sessionReason, targets)
	})
	server.SetAddTarget(addTargetFunc(targets, sessionReason))
	var runStore core.RunStore // stays nil, not a nil *FileRunStore
	if runs != nil {
		runStore = runs
	}
	setOwnerRuns(server, sessions, targets, runStore, sessionReason)
	setReviews(server, root, sessions, targets, runStore, sessionReason)
	fmt.Fprintf(stdout, "Switchboard Core listening on local socket. Home: %s\n", root)
	return server.Serve(ctx)
}

// coreStatus is the session and target state a health reply carries.
func coreStatus(sessionState, sessionReason string, targets *core.Targets) healthipc.Status {
	st := healthipc.Status{Sessions: sessionState, SessionsReason: sessionReason}
	if targets == nil {
		return st
	}
	for _, t := range targets.Status() {
		st.Targets = append(st.Targets, healthipc.TargetState{Project: t.ProjectID, Target: t.TargetID,
			Path: t.Path, State: t.State, Reason: t.Reason})
	}
	return st
}

// addTargetFunc registers a target for a target.add request. With no
// registry (it could not be read) every add is refused with the reason.
func addTargetFunc(targets *core.Targets, blockedReason string) healthipc.AddTargetFunc {
	return func(project, target, path string) (healthipc.TargetState, error) {
		if targets == nil {
			return healthipc.TargetState{}, fmt.Errorf("target registry unavailable: %s", blockedReason)
		}
		tg, err := targets.Register(project, target, path)
		if err != nil {
			return healthipc.TargetState{}, err
		}
		return healthipc.TargetState{Project: tg.ProjectID, Target: tg.TargetID, Path: tg.Path,
			State: core.TargetReady}, nil
	}
}

func targetArgsOK(args []string) bool {
	return (len(args) == 1 && args[0] == "list") || (len(args) == 4 && args[0] == "add")
}

// targetCommand runs `sb target list` or `sb target add <project> <target>
// <folder>`. The folder is made absolute here but not resolved: Core refuses
// a symlink or a non-canonical path rather than guessing.
func targetCommand(socket string, args []string, stdout, stderr io.Writer) int {
	if args[0] == "list" {
		resp, err := healthipc.Check(socket)
		if err != nil {
			return fatal(stderr, fmt.Errorf("Core unavailable: %w", err))
		}
		if resp.Sessions == "" {
			return fatal(stderr, errors.New("this Core does not report targets; restart it with the current sb"))
		}
		printTargets(stdout, resp.Targets)
		return 0
	}
	project, target := args[1], args[2]
	folder, err := filepath.Abs(args[3])
	if err != nil {
		return fatal(stderr, err)
	}
	st, err := healthipc.AddTarget(socket, project, target, folder)
	if err != nil {
		return fatal(stderr, fmt.Errorf("target %s/%s not registered: %w", project, target, err))
	}
	fmt.Fprintf(stdout, "Target %s/%s registered: %s (%s)\n", st.Project, st.Target, st.State, st.Path)
	return 0
}

// printStatus writes the `sb status` report. A Core that sends no session
// state is an older Core; its sessions are reported as unknown.
func printStatus(w io.Writer, resp healthipc.Response) {
	fmt.Fprintf(w, "Core: %s\nNetwork used: %t\n", resp.State, resp.NetworkUsed)
	switch {
	case resp.Sessions == "":
		fmt.Fprintln(w, "Agent sessions: unknown (Core did not report them)")
		return
	case resp.SessionsReason != "":
		fmt.Fprintf(w, "Agent sessions: %s: %s\n", resp.Sessions, resp.SessionsReason)
	default:
		fmt.Fprintf(w, "Agent sessions: %s\n", resp.Sessions)
	}
	printTargets(w, resp.Targets)
}

func printTargets(w io.Writer, targets []healthipc.TargetState) {
	ready := 0
	for _, t := range targets {
		if t.State == "ready" {
			ready++
		}
	}
	fmt.Fprintf(w, "Targets: %d ready, %d unavailable\n", ready, len(targets)-ready)
	for _, t := range targets {
		if t.State == "ready" {
			fmt.Fprintf(w, "  %s/%s: ready (%s)\n", t.Project, t.Target, t.Path)
		} else {
			fmt.Fprintf(w, "  %s/%s: %s: %s (%s)\n", t.Project, t.Target, t.State, t.Reason, t.Path)
		}
	}
}

func usage(stderr io.Writer) {
	fmt.Fprintln(stderr, "usage: sb check | serve | status | target list | target add <project> <target> <folder>\n"+
		"       sb run <project> <target> --profile <name> -- <command> [args...]\n"+
		"       sb review <run-id> | apply <run-id> <digest>")
}

func fatal(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "switchboard:", err)
	return 1
}
