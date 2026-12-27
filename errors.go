// Copyright 2026
// license that can be found in the LICENSE file.

package netpacket

import (
	"errors"
	"fmt"
)

// Sentinel errors returned across packet and protocol parsers.
var (
	// ErrEmptyPayload indicates that a packet contains no payload bytes where payload is required.
	ErrEmptyPayload      = errors.New("empty payload")
	// ErrNotImplemented indicates that parsing or handling for the requested protocol is not yet implemented.
	ErrNotImplemented    = errors.New("not implemented yet")
	// ErrShortData indicates that the input byte slice is shorter than the minimum required header or packet length.
	ErrShortData         = errors.New("data too short")
	// ErrCannotParseHeader indicates a structural or validation failure while decoding a protocol header.
	ErrCannotParseHeader = errors.New("cannot parse header")
)

// WrapShortDataErr wraps err with [ErrShortData] to indicate insufficient input bytes for the described target.
func WrapShortDataErr(err error) error {
	return fmt.Errorf("%w for %w", ErrShortData, err)
}

// WrapCannotParseHeaderErr wraps err with [ErrCannotParseHeader] to report a header decoding failure.
func WrapCannotParseHeaderErr(err error) error {
	return fmt.Errorf("%w: %w", ErrCannotParseHeader, err)
}

// WrapNotImplementedErr wraps err with [ErrNotImplemented] to indicate an unimplemented protocol or feature.
func WrapNotImplementedErr(err error) error {
	return fmt.Errorf("%w: %w", ErrNotImplemented, err)
}
