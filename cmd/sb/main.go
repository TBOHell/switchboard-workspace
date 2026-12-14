package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/TBOHell/switchboard-workspace/internal/healthipc"
	"github.com/TBOHell/switchboard-workspace/internal/home"
	"github.com/TBOHell/switchboard-workspace/internal/instance"
)

func main() {
	if len(os.Args) != 2 {
		usage()
		os.Exit(2)
	}
	root, err := home.Resolve()
	if err != nil {
		fatal(err)
	}
	if err := home.Ensure(root); err != nil {
		fatal(err)
	}
	switch os.Args[1] {
	case "check":
		fmt.Printf("Switchboard Core home: %s\nStatus: ready (M0 foundation only)\nNetwork: not used\n", root)
	case "serve":
		if err := serve(root); err != nil {
			fatal(err)
		}
	case "status":
		resp, err := healthipc.Check(filepath.Join(root, "runtime", "core.sock"))
		if err != nil {
			fatal(fmt.Errorf("Core unavailable: %w", err))
		}
		fmt.Printf("Core: %s\nNetwork used: %t\n", resp.State, resp.NetworkUsed)
	default:
		usage()
		os.Exit(2)
	}
}

func serve(root string) error {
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
	fmt.Printf("Switchboard Core listening on local socket. Home: %s\n", root)
	return server.Serve(ctx)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: sb check | serve | status")
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "switchboard:", err)
	os.Exit(1)
}
