package main

import (
	"fmt"
	"os"

	"github.com/TBOHell/switchboard-workspace/internal/home"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "check" {
		fmt.Fprintln(os.Stderr, "usage: sb check")
		os.Exit(2)
	}
	root, err := home.Resolve()
	if err != nil {
		fmt.Fprintln(os.Stderr, "switchboard:", err)
		os.Exit(1)
	}
	if err := home.Ensure(root); err != nil {
		fmt.Fprintln(os.Stderr, "switchboard:", err)
		os.Exit(1)
	}
	fmt.Printf("Switchboard Core home: %s\nStatus: ready (M0 foundation only)\nNetwork: not used\n", root)
}
