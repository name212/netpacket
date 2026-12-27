// Copyright 2026
// license that can be found in the LICENSE file.

//go:build !linux

package device

import "runtime"

func newOSProvider() (provider, error) {
	return nil, wrapOSNotImplementedErr(runtime.GOOS)
}
