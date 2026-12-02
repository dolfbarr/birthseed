package main

import (
	"fmt"
	"io"
	"os"
)

const version = "0.1.0-dev"

func run(args []string, out io.Writer) int {
	for _, a := range args {
		if a == "--version" || a == "-v" {
			_, _ = fmt.Fprintf(out, "worldline %s\n", version)
			return 0
		}
	}
	_, _ = fmt.Fprintf(out, "worldline %s (headless/TUI milestones pending)\n", version)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}
