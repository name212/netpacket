// Copyright 2026
// license that can be found in the LICENSE file.

package firewall

import (
	"errors"
	"fmt"
)

// Sentinel errors returned by firewall configuration, parsing, and execution operations.
var (
	// ErrOSNotImplemented indicates that host firewall management is not supported on the current operating system.
	ErrOSNotImplemented = errors.New("not implemented for os")
	// ErrInvalidConfig indicates invalid table/set/rule identifiers, options, or rule parameters.
	ErrInvalidConfig = errors.New("invalid firewall configuration")
	// ErrInvalidIPSet indicates malformed `elements = { ... }` input or address family mismatch.
	ErrInvalidIPSet = errors.New("invalid ip set definition")
	// ErrNFTNotFound indicates that the nftables userspace binary could not be located.
	ErrNFTNotFound = errors.New("nft binary not found")
	// ErrNFTCommandFailed indicates that executing the nftables binary returned a non-zero exit status.
	ErrNFTCommandFailed = errors.New("nft command failed")
)

//nolint:unused
func wrapOSNotImplementedErr(goos string) error {
	return fmt.Errorf("%w %s", ErrOSNotImplemented, goos)
}
