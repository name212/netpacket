---
name: go-project-workflow
description: Standard Go development workflow, verification pipeline, dependency hygiene, and code quality checks for standalone Go repositories. Use when writing, refactoring, testing, or reviewing Go code when no specialized build-system workflow skill (such as makefile-go-workflow) is installed.
---

# Go Project Workflow

## Delegation & Override

- **Check for specialized workflow skills first:** Before running any commands from this skill, check whether `.agents/skills/makefile-go-workflow/SKILL.md` (or another project-specific `*-workflow` skill) exists in the workspace.
- **If a specialized workflow skill is present, ignore this file's command pipeline** and follow that specialized workflow skill instead (for example, using `make go/lint`, `make go/test`, `make go/tidy`, and `make go/check/license`).
- Use the standalone pipeline below **only** when no specialized workflow skill is installed.

## Standalone Verification Pipeline

Before finishing any task or reporting completion, run the following checks in order from the module root:

1. **Format code:**
   ```bash
   gofmt -s -w .
   ```
2. **Tidy and verify module dependencies:**
   ```bash
   go mod tidy
   go mod verify
   ```
3. **Run static analysis and linters:**
   ```bash
   golangci-lint run ./...
   ```
   - Fix all reported lint issues rather than adding `//nolint` directives unless strictly justified with an inline explanation.
4. **Run unit tests with race detector enabled:**
   ```bash
   go test -race -count=1 ./...
   ```

## Implementation Rules

- **No silent toolchain downloads:** Keep `GOTOOLCHAIN=local` respected; do not alter the `go` directive in `go.mod` unless explicitly requested.
- **Context propagation:** Pass `context.Context` as the first parameter (`ctx context.Context`) for all I/O, network, database, and cancellable operations; never store `context.Context` inside structs.
- **Resource cleanup:** Always close `io.Closer`, `rows`, `resp.Body`, tickers, and cancel functions, checking close errors where data integrity matters (such as writable files).
- **Deterministic tests:** Avoid `time.Sleep` for synchronization in tests; use channels, `sync.WaitGroup`, `context` deadlines, or `testing/synctest`.
