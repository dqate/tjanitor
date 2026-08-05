package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/dqate/tjanitor/internal/janitor"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	root, rest := splitRoot(args)
	fs := flag.NewFlagSet("tjanitor", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	ttl := fs.Duration("ttl", 24*time.Hour, "minimum directory age")
	dryRun := fs.Bool("dry-run", false, "report without deleting")
	if err := fs.Parse(rest); err != nil {
		return 2
	}
	if root == "" {
		fmt.Fprintln(os.Stderr, "usage: tjanitor <root> --ttl 24h [--dry-run]")
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "unexpected argument: %s\n", fs.Arg(0))
		return 2
	}
	result, err := janitor.Run(janitor.Options{Root: root, TTL: *ttl, DryRun: *dryRun})
	if err != nil {
		fmt.Fprintf(os.Stderr, "tjanitor: %v\n", err)
		return 1
	}
	printResult(result)
	return 0
}

func splitRoot(args []string) (string, []string) {
	if len(args) == 0 {
		return "", args
	}
	if strings.HasPrefix(args[0], "-") {
		return "", args
	}
	return args[0], args[1:]
}

func printResult(result janitor.Result) {
	mode := "remove"
	if result.DryRun {
		mode = "dry-run"
	}
	fmt.Printf("root: %s\n", result.Root)
	fmt.Printf("ttl: %s\n", result.TTL)
	fmt.Printf("mode: %s\n", mode)
	fmt.Printf("matched: %d kept: %d removed: %d failures: %d\n", len(result.Matched), result.Kept, len(result.Removed), len(result.Failures))
	for _, name := range result.Matched {
		if result.DryRun {
			fmt.Printf("candidate: %s\n", name)
		}
	}
	for _, name := range result.Removed {
		fmt.Printf("removed: %s\n", name)
	}
	for _, failure := range result.Failures {
		fmt.Fprintf(os.Stderr, "failure: %s\n", failure)
	}
}
