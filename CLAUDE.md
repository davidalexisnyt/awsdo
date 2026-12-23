# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`awsdo` is a Go CLI tool that simplifies AWS operations — SSO login, EC2 instance discovery, SSM terminal sessions, and database bastion tunneling. It wraps the AWS CLI (no SDK) and stores state in a JSON config file under ~/.awsdo.

## Build and Test Commands

```bash
# Build for current platform
task build
# or: go build -ldflags="-s -w"

# Cross-platform builds (Windows, Linux amd64, macOS amd64/arm64)
task buildall

# Run the tests (no AWS access needed; a fake `aws` script stands in for the CLI)
go test ./...
```

## Code Architecture

**Single-package flat structure** — all files are `package main` in the root. No subdirectories for Go code.

**One router for both modes.** The one-shot CLI (`main.go`) and the REPL (`repl.go`) both call `dispatchCommand` in `commands.go`, which returns an error and never exits. Callers report the error: `main` exits 1, the REPL prints it and continues. To add a command, edit `commands.go` only. Resources and their verbs live in `resourceTable`, which drives both `bastions add` and `add bastion`, and builds the usage and error messages.

**Key files by concern:**
- `main.go` — CLI entry point; version string lives here; `readOnlyCommands` skips history and config saving
- `commands.go` — shared command dispatcher and `resourceTable`
- `repl.go` — interactive REPL: raw-mode line editing, REPL-only commands (`clear`, `:help`)
- `config.go` — `Configuration` struct, JSON serialization, `loadConfiguration`/`saveConfiguration`
- `aws_queries.go` — `runAWSQuery` plus RDS and EC2 queries; every AWS CLI failure returns an error carrying stderr
- `login.go` — `login`, `isLoggedIn`, `ensureLoggedIn` (use this before any AWS call)
- `instances.go` / `bastion.go` — instance and bastion commands (list, add, update, remove, rename; bastion also `set` and tunneling)
- `tunnel_session.go` — bastion tunnel keepalive and auto-reconnect
- `terminal.go` — SSM terminal sessions
- `profiles.go`, `init.go` — profile commands and the setup wizard
- `history.go` — persistent command history (`~/.awsdo/history`)
- `help.go` — help topics and the documentation server

**Shared building blocks — reuse these instead of copying:**
- `table.go` — `printTable`, `printProfileTables`, `printEC2InstanceTable`
- `prompt.go` — `askForLine`, `askForNumber`, `reportCommandResult`
- `filter_input.go` — `resolveFilter` (`--filter`, then `-f`, then saved value, then prompt)
- `profile_resolution.go` — `resolveProfileForName` (finds the profile that holds a named bastion or instance)
- `arg_partitioning.go` — `partitionFlagArgs` (lets flags follow a positional name; assumes every flag takes a value)
- `utils.go` — filter validation, ID generation, free-port search; `utils_unix.go` / `utils_windows.go` hold platform signal handling

**Library code must not call `os.Exit`.** Return errors and let `main` decide. The REPL would otherwise die on the first failure.

**Configuration model:**
```
Configuration
└── Profiles[profileName]
    ├── DefaultInstance
    ├── Instances[name]
    └── Bastions[name] → { Instance, Host, Port, LocalPort, Filter, ... }
```
Config is stored at `~/.awsdo/config.json` (a legacy `awsdo_config.json` next to the executable is migrated on startup). A leading `--config <file>` (`global_flags.go`) swaps in another file, with history in `<file>.history`; use it for manual testing so the real config stays safe. Every command follows: load config → execute → save config.

**Bastion filters.** A bastion's `Filter` is a substring of the RDS database identifier and is used only for the RDS search. The bastion EC2 instance search always uses `bastionNameFilter` (`"bastion"`).

**AWS CLI wrapper pattern** — the tool shells out to `aws` via `exec.Command()` rather than using the AWS SDK. This means AWS CLI must be installed and configured on the host. Go through `runAWSQuery` for queries, so a failure is never mistaken for an empty result.

**Embedded help** — `help/*.txt` files are embedded via `//go:embed` into the binary. `docs/` holds the HTML served by the `docs` command. When command behavior changes, update `help/*.txt`, `README.md` and `docs/index.html` together.

**Port allocation** — bastion tunnels auto-discover free local ports starting at 7000 via TCP listener checks.

## Testing

Tests sit next to the code (`*_test.go`) and must not need AWS credentials. To test code that runs `aws`, use `installFakeAWS` in `aws_queries_test.go`, which puts a stub script first on `PATH`. Use table-driven tests.

## Release Process

Version is tracked as a string constant in `main.go`. The GitHub Actions workflow (`.github/workflows/release.yml`) auto-detects version bumps, increments the patch version, builds all platforms, and publishes a GitHub Release. To cut a release, update the version in `main.go`.
