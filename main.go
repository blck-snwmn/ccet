package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: ccet <command> [args...]")
		os.Exit(2)
	}

	// Extract command and arguments
	command := os.Args[1]
	args := os.Args[2:]

	// Create command
	cmd := exec.Command(command, args...)

	// Connect stdin, stdout, stderr
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Run the command
	err := cmd.Run()
	
	// Handle exit status
	if err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			// Command exited with non-zero status
			// Always exit with status 2 for ClaudeCode hooks
			os.Exit(2)
		}
		// Command failed to start
		fmt.Fprintf(os.Stderr, "ccet: failed to execute command: %v\n", err)
		os.Exit(2)
	}

	// Command succeeded with status 0
	os.Exit(0)
}