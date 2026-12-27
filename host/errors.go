// Copyright 2026
// license that can be found in the LICENSE file.

package host

import (
	"errors"
	"fmt"
)

// Sentinel errors returned by network device inspection functions.
var (
	// ErrOSNotImplemented indicates that network device discovery is not supported on the current operating system.
	ErrOSNotImplemented = errors.New("not implemented for os")
	// ErrNotFound indicates that a requested network interface (such as default or loopback) was not found.
	ErrNotFound = errors.New("network interface not found")
)

//nolint:unused
func wrapOSNotImplementedErr(goos string) error {
	return fmt.Errorf("%w %s", ErrOSNotImplemented, goos)
}
