---
name: makefile-go-workflow
description: Go development, linting, license header enforcement, dependency tidying, testing, and building workflow using makefile-inc/go targets. Overrides go-project-workflow whenever present.
---

# Makefile-Go Development Workflow

This repository uses **[makefile-inc/go](https://github.com)** (`makefile-go/include.mk.inc`).
**Override rule:** Always use the `make` targets defined below instead of running raw `go test`, `golangci-lint`, `go mod tidy`, or `go build` commands directly. Ignore the standalone command pipeline in `go-project-workflow`.

## Dev Container Binary Reuse (`golangci-lint`)

`makefile-go` resolves `golangci-lint` via `$(BINARIES_PATH)/golangci-lint` (by default `.bin/golangci-lint`) and checks its version against `GOLANGCI_VERSION`.
Inside our Go dev container, `golangci-lint` is already pre-installed globally at `/usr/local/bin/golangci-lint`.

Before running `make go/lint` for the first time in a clean workspace (if `.bin/golangci-lint` does not exist yet), link the pre-installed container binary instead of downloading it from GitHub:

```bash
if [ -x /usr/local/bin/golangci-lint ] && [ ! -e .bin/golangci-lint ]; then
  mkdir -p .bin && ln -s /usr/local/bin/golangci-lint .bin/golangci-lint
fi
```

## License Header Generation

Every `.go` file in the repository must start with the standard license header checked by `make go/check/license`:

```go
// Copyright 2026
// license that can be found in the LICENSE file.

package mypkg
```

- When creating **any new `.go` file** (including `*_test.go` and `doc.go`), always prepend this exact two-line header (using the current year, e.g., `2026`) before the `package` clause.
- If `make go/check/license` reports missing headers on existing files, add the header to each listed file and re-run `make go/check/license`.

## Verification Pipeline

Before completing any task or reporting success, execute the following `make` targets in order:

1. **Format code:**
   ```bash
   gofmt -s -w .
   ```
2. **Verify license headers across all Go modules:**
   ```bash
   make go/check/license
   ```
3. **Verify `.gitignore` rules are in sync with `makefile-common` and `makefile-go`:**
   ```bash
   make go/check/gitignore
   ```
4. **Tidy module dependencies and verify clean `go.mod` / `go.sum`:**
   ```bash
   make go/tidy
   make go/check/no-tidy
   ```
5. **Run linter across all Go modules (requires `.golangci.yaml` in repo root):**
   ```bash
   make go/lint
   ```
   - To auto-fix supported linter issues, run `make go/lint/fix`, then inspect the diff and re-run `make go/lint`.
6. **Run unit tests across all Go modules:**
   - Standard run:
     ```bash
     make go/test
     ```
   - Race detector + forced cache bypass (required before finalizing concurrency changes or completing a feature):
     ```bash
     make go/test/race
     ```
   - Optional `make go/test` parameters when needed:
     - `GO_TEST_PARALLEL=1` — disable package test parallelism (`-p 1`).
     - `GO_TEST_TAGS=tag1,tag2` — pass comma-separated build tags.
     - `GO_TEST_FORCE_RESTART=true` — bypass Go test cache (`-count=1`).
7. **Verify application builds (when `build/*` targets exist in `Makefile`):**
   - Inspect the root `Makefile` for project-specific `build/*` targets (e.g., `make build/app` or `make ci/build`) and run them to ensure binaries compile cleanly.

## `makefile-inc/go` Conventions & Caveats

- **Multi-module support:** `go/tidy`, `go/lint`, and `go/test` automatically discover all `go.mod` directories in the repository via `FIND_GO_MODULES_CMD` and run per module.
- **Recursive `make` for chained builds:** Never chain multiple targets that depend on `go/build/current` (or `go/build/linux`, `go/build/all`) as prerequisites of a single rule, because GNU Make caches target execution within one invocation. Always invoke them sequentially via `$(MAKE)`:
  ```makefile
  build/all-apps:
  	@\$(MAKE) build/api
  	@\$(MAKE) build/worker
  ```
- **Static vs. dynamic builds:** By default, `go/build/*` builds static binaries (`CGO_ENABLED=0` with `-ldflags="-s -w -extldflags '-static'"`). Only set `GO_BUILD_DYNAMIC=true` when CGO is explicitly required.
