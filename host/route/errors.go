// Copyright 2026
// license that can be found in the LICENSE file.

package route

import (
	"errors"
	"fmt"
)

// Sentinel errors returned by routing table operations.
var (
	// ErrOSNotImplemented indicates that route manipulation is not supported on the current operating system.
	ErrOSNotImplemented = errors.New("not implemented for os")
	// ErrInvalidRoute indicates that the supplied [Route] specification is incomplete or malformed.
	ErrInvalidRoute = errors.New("invalid route")
)

//nolint:unused
func wrapOSNotImplementedErr(goos string) error {
	return fmt.Errorf("%w %s", ErrOSNotImplemented, goos)
}
