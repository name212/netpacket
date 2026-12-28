// Copyright 2026
// license that can be found in the LICENSE file.

//go:build !linux

package route

import "runtime"

func newOSRouteProvider() (routeProvider, error) {
	//nolint:unused
	return nil, wrapOSNotImplementedErr(runtime.GOOS)
}
