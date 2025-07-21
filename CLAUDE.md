# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

ccet (ClaudeCode Error Transformer) is a simple command wrapper that transforms non-zero exit codes to status code 2, ensuring ClaudeCode hooks properly block on errors.

## Common Commands

### Build
```bash
go build -o ccet
```

### Test the tool
```bash
# Test with successful command
./ccet echo "test"

# Test with failing command (should exit with code 2)
./ccet false

# Test with non-existent command (should show error and exit with code 2)
./ccet nonexistent-command
```

## Architecture

This is a single-file Go application (`main.go`) with no external dependencies. The implementation:

1. Parses command-line arguments to extract the command and its arguments
2. Creates an `exec.Command` with the provided command
3. Connects stdin/stdout/stderr directly to preserve all output
4. Executes the command using `cmd.Run()`
5. Transforms any non-zero exit code to 2 (the only blocking error code for ClaudeCode hooks)

## Key Implementation Details

- Uses `os/exec` package for command execution
- Error handling distinguishes between:
  - Command execution failures (exit code != 0) → transformed to exit code 2
  - Command startup failures (e.g., command not found) → error message to stderr + exit code 2
- All output streams are passed through transparently to maintain the original command's behavior