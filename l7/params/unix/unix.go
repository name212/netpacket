// Copyright 2026
// license that can be found in the LICENSE file.

package unix

import (
	"fmt"
	"strings"
)

// SocketPrefix is the URI-style scheme prefix identifying a UNIX domain socket bind address.
const (
	SocketPrefix = "unix:"
)

// ExtractUnixSocketPath strips [SocketPrefix] from addr and returns the socket filesystem path.
// It returns an error if the resulting path is empty.
func ExtractUnixSocketPath(addr string) (string, error) {
	res := strings.TrimPrefix(addr, SocketPrefix)
	if res == "" {
		return "", fmt.Errorf("unix socket path is empty")
	}

	return res, nil
}

// IsUnix reports whether addr starts with [SocketPrefix].
func IsUnix(addr string) bool {
	return strings.HasPrefix(addr, SocketPrefix)
}
