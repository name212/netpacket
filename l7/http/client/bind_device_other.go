// Copyright 2026
// license that can be found in the LICENSE file.

//go:build !linux

package client

import (
	"fmt"
	"runtime"
	"syscall"
)

func bindToDeviceControl(ifaceName string) func(network, address string, c syscall.RawConn) error {
	return func(_, _ string, _ syscall.RawConn) error {
		return fmt.Errorf("bind to device '%s' is not supported on os %s", ifaceName, runtime.GOOS)
	}
}
