package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCCET(t *testing.T) {
	tmpDir := t.TempDir()
	ccetPath := filepath.Join(tmpDir, "ccet")
	
	cmd := exec.Command("go", "build", "-o", ccetPath, ".")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build ccet: %v\nOutput: %s", err, output)
	}

	tests := []struct {
		name           string
		command        []string
		expectedExit   int
		expectedOutput string
		expectedError  string
	}{
		{
			name:         "successful command",
			command:      []string{"echo", "hello world"},
			expectedExit: 0,
			expectedOutput: "hello world\n",
		},
		{
			name:         "failing command - false",
			command:      []string{"false"},
			expectedExit: 2,
		},
		{
			name:         "failing command - exit 1 without stderr",
			command:      []string{"sh", "-c", "echo stdout; exit 1"},
			expectedExit: 2,
			expectedOutput: "", // stdout is redirected to stderr, so stdout should be empty
			expectedError: "stdout\n", // stdout should be redirected to stderr
		},
		{
			name:         "failing command - exit 1 with stderr",
			command:      []string{"sh", "-c", "echo error >&2; exit 1"},
			expectedExit: 1, // should keep exit code 1 when stderr exists
			expectedError: "error\n",
		},
		{
			name:         "failing command - exit 42",
			command:      []string{"sh", "-c", "exit 42"},
			expectedExit: 42, // should keep original exit code
		},
		{
			name:         "non-existent command",
			command:      []string{"nonexistent-command-that-should-not-exist"},
			expectedExit: 2,
			expectedError: "exec: \"nonexistent-command-that-should-not-exist\"",
		},
		{
			name:         "command with both stdout and stderr exit 0",
			command:      []string{"sh", "-c", "echo stdout; echo stderr >&2; exit 0"},
			expectedExit: 0,
			expectedOutput: "stdout\n",
			expectedError: "stderr\n",
		},
		{
			name:         "command with both stdout and stderr exit 1",
			command:      []string{"sh", "-c", "echo stdout; echo stderr >&2; exit 1"},
			expectedExit: 1, // should keep exit code 1 when stderr exists
			expectedOutput: "stdout\n",
			expectedError: "stderr\n",
		},
		{
			name:         "exit 1 with only stdout",
			command:      []string{"sh", "-c", "echo 'only stdout'; exit 1"},
			expectedExit: 2,
			expectedOutput: "", // stdout is redirected to stderr, so stdout should be empty
			expectedError: "only stdout\n", // stdout redirected to stderr
		},
		{
			name:         "exit 2 without output",
			command:      []string{"sh", "-c", "exit 2"},
			expectedExit: 2, // should keep original exit code
		},
		{
			name:         "exit 3 with stdout",
			command:      []string{"sh", "-c", "echo test; exit 3"},
			expectedExit: 3, // should keep original exit code
			expectedOutput: "test\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(ccetPath, tt.command...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			err := cmd.Run()
			
			exitCode := 0
			if err != nil {
				if exitError, ok := err.(*exec.ExitError); ok {
					exitCode = exitError.ExitCode()
				} else {
					t.Fatalf("Unexpected error type: %v", err)
				}
			}

			if exitCode != tt.expectedExit {
				t.Errorf("Expected exit code %d, got %d", tt.expectedExit, exitCode)
			}

			if tt.expectedOutput != "" && stdout.String() != tt.expectedOutput {
				t.Errorf("Expected stdout %q, got %q", tt.expectedOutput, stdout.String())
			}

			if tt.expectedError != "" {
				if tt.command[0] == "nonexistent-command-that-should-not-exist" {
					if !bytes.Contains(stderr.Bytes(), []byte(tt.expectedError)) {
						t.Errorf("Expected stderr to contain %q, got %q", tt.expectedError, stderr.String())
					}
				} else if stderr.String() != tt.expectedError {
					t.Errorf("Expected stderr %q, got %q", tt.expectedError, stderr.String())
				}
			}
		})
	}
}