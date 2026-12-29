// Copyright 2026
// license that can be found in the LICENSE file.

package unix

import (
	"fmt"
	"strings"
)

// SocketPrefix is the URL-style scheme prefix identifying a UNIX domain socket bind address.
const (
	SocketPrefix = "unix://"

	// LegacySocketPrefix is the legacy single-colon prefix kept for backward compatibility.
	LegacySocketPrefix = "unix:"
)

// ExtractUnixSocketPath strips [SocketPrefix] (or [LegacySocketPrefix]) from addr and returns the socket filesystem path.
// It returns an error if addr does not target a UNIX socket or the resulting path is empty.
func ExtractUnixSocketPath(addr string) (string, error) {
	var res string

	switch {
	case strings.HasPrefix(addr, SocketPrefix):
		res = strings.TrimPrefix(addr, SocketPrefix)
	case strings.HasPrefix(addr, LegacySocketPrefix):
		res = strings.TrimPrefix(addr, LegacySocketPrefix)
	default:
		return "", fmt.Errorf("address '%s' is not unix socket", addr)
	}

	if res == "" {
		return "", fmt.Errorf("unix socket path is empty")
	}

	return res, nil
}

// IsUnix reports whether addr starts with [SocketPrefix] or [LegacySocketPrefix].
func IsUnix(addr string) bool {
	return strings.HasPrefix(addr, SocketPrefix) || strings.HasPrefix(addr, LegacySocketPrefix)
}
