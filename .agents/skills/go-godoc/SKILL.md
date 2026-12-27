---
name: go-godoc
description: Enforce complete, idiomatic godoc documentation for all exported packages, types, struct fields, interfaces, functions, methods, constants, and variables, especially under /pkg. Use when creating or modifying exported Go symbols or public packages.
---

# Go Documentation Standards (godoc)

Every exported symbol in public packages—especially anything under `pkg/` (or `**/pkg/**`)—must have clear, accurate, idiomatic **godoc** comments.

## Scope & Mandatory Coverage

When adding or modifying Go code in `pkg/` (and any non-`internal` library packages), ensure **100% godoc coverage** for:

1. **Packages:** Every package must have a package-level doc comment (`// Package <name> ...`) either in `doc.go` or immediately above the `package <name>` declaration in the primary file (with no blank line between the comment and `package`).
2. **Exported Types (`struct`, `interface`, type aliases/definitions):** Document what the type represents, its lifecycle, and concurrency guarantees (e.g., whether it is safe for concurrent use by multiple goroutines).
3. **Exported Struct Fields:** Every exported field inside an exported struct must have a doc comment explaining its purpose, valid values, units (e.g., milliseconds, bytes), and default behavior when zero-valued.
4. **Exported Functions and Methods:** Document what the function/method does, its parameters (if non-obvious), return values, error conditions, and side effects.
5. **Exported Constants and Variables:** Document every exported `const` and `var` (or grouped `const (...)` / `var (...)` block and each exported item within it), including sentinel errors (`Err...`).

## Formatting & Style Rules

- **Start with the exact identifier name:** Every doc comment must begin with `// <IdentifierName> ...` as a complete English sentence ending with a period.
  - Good: `// Client manages HTTP requests to the upstream API.`
  - Bad: `// Struct for HTTP client` or `// manages HTTP requests`
- **No blank lines before declarations:** Never leave an empty line between a godoc comment and the declaration it documents, otherwise `go doc` / `pkgsite` will ignore it.
- **Keep comments focused on behavior and contracts:**
  - Describe *what* the symbol does and its invariants, not line-by-line implementation details.
  - Explicitly note ownership, `nil` handling, and required cleanup (e.g., `// Close releases underlying connections and must be called when Client is no longer needed.`).
- **Use standard godoc conventions (Go 1.19+):**
  - Use blank comment lines (`//`) to separate paragraphs.
  - Indent code examples with a single tab (`//\t...`) so `go doc` renders them as preformatted code blocks.
  - Reference other symbols using `[SymbolName]` or `[pkg.SymbolName]` doc links where helpful.

## Example

```go
// Package limiter provides token-bucket rate limiting for outbound operations.
package limiter

import (
	"context"
	"errors"
	"time"
)

// ErrClosed is returned when [Limiter.Allow] or [Limiter.Wait] is called after [Limiter.Close].
var ErrClosed = errors.New("limiter: closed")

// Config defines parameters for constructing a [Limiter].
type Config struct {
	// Rate is the maximum number of sustained events allowed per second.
	// Must be greater than zero.
	Rate float64

	// Burst is the maximum number of tokens that can accumulate for short spikes.
	// If zero, defaults to 1.
	Burst int

	// Timeout bounds how long [Limiter.Wait] blocks when no context deadline is set.
	// Zero means no additional timeout beyond the caller's context.
	Timeout time.Duration
}

// Limiter controls the frequency of events across concurrent goroutines.
// Limiter is safe for concurrent use by multiple goroutines.
type Limiter struct {
	// unexported fields...
}

// New creates a [Limiter] configured with cfg.
// It returns an error if cfg.Rate is less than or equal to zero.
func New(cfg Config) (*Limiter, error) {
	// ...
}

// Wait blocks until a token is available, ctx is canceled, or the limiter is closed.
// It returns [ErrClosed] if the limiter has been closed.
func (l *Limiter) Wait(ctx context.Context) error {
	// ...
}
```

## Verification

Before completing work on any `pkg/` package, verify rendered documentation locally:

```bash
go doc -all ./pkg/<package-name>
```

Confirm that every exported type, field, function, method, constant, and variable appears with a clean, well-formed description.
