// Copyright 2026
// license that can be found in the LICENSE file.

package tun

import (
	"errors"
	"fmt"
)

// Sentinel errors returned by TUN device management functions.
var (
	// ErrOSNotImplemented indicates that TUN device management is not supported on the current operating system.
	ErrOSNotImplemented = errors.New("not implemented for os")
	// ErrInvalidConfig indicates invalid TUN options, index, MTU, or address parameters.
	ErrInvalidConfig = errors.New("invalid tun configuration")
	// ErrAlreadyExistsMismatch indicates that the target TUN interface already exists with different settings.
	ErrAlreadyExistsMismatch = errors.New("tun interface already exists with different configuration")
)

//nolint:unused
func wrapOSNotImplementedErr(goos string) error {
	return fmt.Errorf("%w %s", ErrOSNotImplemented, goos)
}
