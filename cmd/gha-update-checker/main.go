package main

import (
	"flag"
	"fmt"
	"os"

	"gha-update-checker/internal/parser"
	"gha-update-checker/internal/checker"
)

func main() {
	workflowPath := flag.String("file", ".github/workflows", "Path to workflow file or directory")
	flag.Parse()

	if *workflowPath == "" {
		fmt.Fprintf(os.Stderr, "Error: workflow file path is required\n")
		flag.Usage()
		os.Exit(1)
	}

	// Parse workflow file(s)
	workflows, err := parser.ParseWorkflows(*workflowPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing workflows: %v\n", err)
		os.Exit(1)
	}

	// Check for outdated actions
	results, err := checker.CheckActions(workflows)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error checking actions: %v\n", err)
		os.Exit(1)
	}

	// Display results
	if len(results) == 0 {
		fmt.Println("✓ All actions are up to date!")
		return
	}

	fmt.Printf("Found %d outdated action(s):\n\n", len(results))
	for _, result := range results {
		fmt.Printf("  %s\n", result.Action)
		fmt.Printf("    Current: %s\n", result.CurrentVersion)
		fmt.Printf("    Latest:  %s\n", result.LatestVersion)
		fmt.Printf("    File:    %s\n\n", result.File)
	}

	os.Exit(1)
}
