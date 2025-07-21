package main

import (
	"bytes"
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

	// Connect stdin
	cmd.Stdin = os.Stdin

	// Create buffers to capture stdout and stderr
	var stdoutBuf, stderrBuf bytes.Buffer
	
	// Capture output in buffers
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	// Run the command
	err := cmd.Run()
	
	// Write captured stderr to actual stderr
	if stderrBuf.Len() > 0 {
		os.Stderr.Write(stderrBuf.Bytes())
	}
	
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			// Get the actual exit code
			exitCode := exitErr.ExitCode()
			
			// Check if exit code is 1 and stderr is empty
			if exitCode == 1 && stderrBuf.Len() == 0 {
				// Redirect stdout to stderr
				if stdoutBuf.Len() > 0 {
					os.Stderr.Write(stdoutBuf.Bytes())
				}
				os.Exit(2)
			}
			
			// For all other cases, write stdout normally
			if stdoutBuf.Len() > 0 {
				os.Stdout.Write(stdoutBuf.Bytes())
			}
			os.Exit(exitCode)
		}
		// Command failed to start
		fmt.Fprintf(os.Stderr, "ccet: failed to execute command: %v\n", err)
		os.Exit(2)
	}

	// Command succeeded with status 0
	// Write stdout normally
	if stdoutBuf.Len() > 0 {
		os.Stdout.Write(stdoutBuf.Bytes())
	}
	os.Exit(0)
}