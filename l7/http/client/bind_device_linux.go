// Copyright 2026
// license that can be found in the LICENSE file.

//go:build linux

package client

import (
	"fmt"
	"syscall"
)

func bindToDeviceControl(ifaceName string) func(network, address string, c syscall.RawConn) error {
	return func(_, _ string, c syscall.RawConn) error {
		var sockErr error

		err := c.Control(func(fd uintptr) {
			sockErr = syscall.SetsockoptString(int(fd), syscall.SOL_SOCKET, syscall.SO_BINDTODEVICE, ifaceName)
		})
		if err != nil {
			return fmt.Errorf("raw conn control for device '%s': %w", ifaceName, err)
		}

		if sockErr != nil {
			return fmt.Errorf("setsockopt SO_BINDTODEVICE '%s': %w", ifaceName, sockErr)
		}

		return nil
	}
}
