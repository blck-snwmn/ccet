# ccet - ClaudeCode Error Transformer

ccet is a simple command wrapper that transforms non-zero exit codes to status code 2, ensuring ClaudeCode hooks properly block on errors.

## Background

ClaudeCode hooks have specific exit code behaviors:
- **Exit code 0**: Success, execution continues
- **Exit code 2**: Blocking error, stderr is fed back to Claude
- **Other exit codes**: Non-blocking error, stderr shown to user but execution continues

This can cause linter or formatter errors (which often exit with code 1) to be silently ignored.

## Installation

```bash
go install github.com/blck-snwmn/ccet@latest
```

## Usage

```bash
ccet <command> [args...]
```

### Examples

```bash
# Run linters
ccet golangci-lint run
ccet npm run lint
ccet ruff check .

# Run formatters
ccet gofmt -l .
ccet npm run format:check
```

## ClaudeCode Hooks Configuration

Example `.claude/hooks.json`:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Write|Edit",
        "hooks": [
          {
            "type": "command",
            "command": "ccet golangci-lint run"
          }
        ]
      }
    ]
  }
}
```

## How it Works

1. Executes the specified command with all provided arguments
2. Streams stdout and stderr in real-time
3. If the command exits with any non-zero status, ccet exits with status 2
4. If the command succeeds (exit 0), ccet also exits with 0