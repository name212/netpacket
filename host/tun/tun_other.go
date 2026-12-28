// Copyright 2026
// license that can be found in the LICENSE file.

//go:build !linux

package tun

import "runtime"

func newOSTunProvider() (tunProvider, error) {
	//nolint:unused
	return nil, wrapOSNotImplementedErr(runtime.GOOS)
}
