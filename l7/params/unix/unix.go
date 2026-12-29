// Copyright 2026
// license that can be found in the LICENSE file.

package unix

import (
	"fmt"
	"os"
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

// SplitUnixURL splits a "unix://" (or legacy "unix:") URL into the filesystem socket path
// and the remaining HTTP request path with optional query/fragment (defaulting to "/").
//
// Resolution order for separating socket path from HTTP path:
//  1. Explicit ':' delimiter after the socket path (e.g. "unix:///var/run/app:/api/v1/user").
//  2. Filesystem probe via [os.Stat] walking path segments to find an existing UNIX socket file.
//  3. Fallback segment match ending with ".sock" or ".socket" when the socket file does not exist yet.
//  4. Entire path treated as the socket path with HTTP path "/".
func SplitUnixURL(raw string) (string, string, error) {
	fullPath, err := ExtractUnixSocketPath(raw)
	if err != nil {
		return "", "", err
	}

	if idx := strings.IndexByte(fullPath, ':'); idx != -1 {
		sock := fullPath[:idx]
		if sock == "" {
			return "", "", fmt.Errorf("unix socket path is empty")
		}

		rest := fullPath[idx+1:]
		if rest == "" {
			rest = "/"
		} else if !strings.HasPrefix(rest, "/") {
			rest = "/" + rest
		}

		return sock, rest, nil
	}

	pathOnly := fullPath
	suffix := ""
	if qIdx := strings.IndexAny(fullPath, "?#"); qIdx != -1 {
		pathOnly = fullPath[:qIdx]
		suffix = fullPath[qIdx:]
	}

	if pathOnly == "" {
		return "", "", fmt.Errorf("unix socket path is empty")
	}

	if sock, rest, ok := splitByExistingSocket(pathOnly); ok {
		return sock, ensureLeadingSlash(rest) + suffix, nil
	}

	if sock, rest, ok := splitBySocketExtension(pathOnly); ok {
		return sock, ensureLeadingSlash(rest) + suffix, nil
	}

	if suffix == "" {
		return pathOnly, "/", nil
	}

	return pathOnly, "/" + suffix, nil
}

func splitByExistingSocket(p string) (string, string, bool) {
	for i := 1; i < len(p); i++ {
		if p[i] != '/' {
			continue
		}

		candidate := p[:i]
		info, err := os.Stat(candidate)
		if err == nil && info.Mode()&os.ModeSocket != 0 {
			return candidate, p[i:], true
		}
	}

	return "", "", false
}

func splitBySocketExtension(p string) (string, string, bool) {
	for i := 1; i < len(p); i++ {
		if p[i] != '/' {
			continue
		}

		candidate := p[:i]
		if strings.HasSuffix(candidate, ".sock") || strings.HasSuffix(candidate, ".socket") {
			return candidate, p[i:], true
		}
	}

	return "", "", false
}

func ensureLeadingSlash(p string) string {
	if p == "" {
		return "/"
	}

	if !strings.HasPrefix(p, "/") {
		return "/" + p
	}

	return p
}
