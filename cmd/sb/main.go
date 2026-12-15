package main

import (
	"context"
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
// and "serve") call home.Ensure; "status" is read-only and never creates
// directories or changes permissions.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		usage(stderr)
		return 2
	}
	command := args[0]
	if command != "check" && command != "serve" && command != "status" {
		usage(stderr)
		return 2
	}
	root, err := home.Resolve()
	if err != nil {
		return fatal(stderr, err)
	}
	if command == "status" {
		if err := home.Inspect(root); err != nil {
			return fatal(stderr, err)
		}
		resp, err := healthipc.Check(filepath.Join(root, "runtime", "core.sock"))
		if err != nil {
			return fatal(stderr, fmt.Errorf("Core unavailable: %w", err))
		}
		fmt.Fprintf(stdout, "Core: %s\nNetwork used: %t\n", resp.State, resp.NetworkUsed)
		return 0
	}
	if err := home.Ensure(root); err != nil {
		return fatal(stderr, err)
	}
	if command == "check" {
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
	// No originals are registered persistently yet.
	sessions := core.StartSessions(ctx, root, nil, func(r core.Recovered) {
		fmt.Fprintf(stdout, "Recovered sandbox scope %s: %s\n", r.Unit, r.Action)
	})
	// Runs left unfinished by a Core that stopped are marked abandoned and
	// their changes kept; nothing is deleted. A store or reconcile failure
	// blocks sessions.
	if runs, err := core.OpenFileRunStore(filepath.Join(root, "staging", "runs")); err != nil {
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
	if sessions.Blocked() {
		fmt.Fprintf(stdout, "Agent sessions: blocked: %v\n", sessions.Err)
	} else {
		fmt.Fprintln(stdout, "Agent sessions: ready (work folder checked, sandbox canary passed)")
	}
	fmt.Fprintf(stdout, "Switchboard Core listening on local socket. Home: %s\n", root)
	return server.Serve(ctx)
}

func usage(stderr io.Writer) {
	fmt.Fprintln(stderr, "usage: sb check | serve | status")
}

func fatal(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "switchboard:", err)
	return 1
}
