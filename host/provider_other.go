// Copyright 2026
// license that can be found in the LICENSE file.

//go:build !linux

package host

import "runtime"

func newOSProvider() (provider, error) {
	//nolint:unused
	return nil, wrapOSNotImplementedErr(runtime.GOOS)
}
