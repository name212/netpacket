// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/name212/netpacket/l7/params/unix"
	l7url "github.com/name212/netpacket/l7/url"
)

var _ Addr = &URLAddr{}

// URLAddr adapts a [*url.URL] to implement [Addr], supplying default ports (80 or 443) when omitted
// and supporting "unix://" (as well as legacy "unix:") UNIX domain socket URLs.
type URLAddr struct {
	url *url.URL
}

// NewURLAddr validates u, normalizes missing ports based on scheme, and returns a [URLAddr].
func NewURLAddr(u *url.URL) (*URLAddr, error) {
	if u == nil {
		return nil, fmt.Errorf("passed nil url to NewURLAddr")
	}

	if u.Scheme == l7url.SchemeUnix || unix.IsUnix(u.Host) {
		raw := u.String()
		if u.Scheme != l7url.SchemeUnix {
			raw = u.Host
		}

		socketPath, httpPath, err := unix.SplitUnixURL(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid unix url for NewURLAddr: %w", err)
		}

		parsedHTTP, err := url.Parse(httpPath)
		if err != nil {
			return nil, fmt.Errorf("invalid unix http path for NewURLAddr: %w", err)
		}

		parsedHTTP.Host = unix.SocketPrefix + socketPath

		return &URLAddr{
			url: parsedHTTP,
		}, nil
	}

	if u.Host == "" {
		return nil, fmt.Errorf("host url is empty for NewURLAddr")
	}

	cpy, err := url.Parse(u.String())
	if err != nil {
		return nil, fmt.Errorf("invalid url for NewURLAddr: %w", err)
	}

	_, _, err = net.SplitHostPort(cpy.Host)
	if err != nil {
		if !strings.Contains(err.Error(), "missing port in address") {
			return nil, err
		}

		scheme := cpy.Scheme
		if scheme == "" {
			scheme = l7url.SchemeHTTP
		}

		switch scheme {
		case l7url.SchemeHTTPS:
			cpy.Host = net.JoinHostPort(cpy.Host, "443")
		case l7url.SchemeHTTP:
			cpy.Host = net.JoinHostPort(cpy.Host, "80")
		default:
			return nil, fmt.Errorf("incorrect scheme '%s' for url should be %s or %s", scheme, l7url.SchemeHTTP, l7url.SchemeHTTPS)
		}
	}

	return &URLAddr{
		url: cpy,
	}, nil
}

// NewURLStrAddr parses u as URL, normalizes missing ports based on scheme, and returns a [URLAddr].
func NewURLStrAddr(u string) (*URLAddr, error) {
	if unix.IsUnix(u) {
		socketPath, httpPath, err := unix.SplitUnixURL(u)
		if err != nil {
			return nil, fmt.Errorf("cannot parse unix url for URLAddr: %w", err)
		}

		parsedHTTP, err := url.Parse(httpPath)
		if err != nil {
			return nil, fmt.Errorf("invalid unix http path for URLAddr: %w", err)
		}

		parsedHTTP.Host = unix.SocketPrefix + socketPath

		return &URLAddr{
			url: parsedHTTP,
		}, nil
	}

	parsed, err := url.Parse(u)
	if err != nil {
		return nil, fmt.Errorf("cannot parse url for URLAddr: %w", err)
	}

	return NewURLAddr(parsed)
}

// NewUnixAddr returns [URLAddr] for a UNIX socket URL/address prefixed with "unix://" (or legacy "unix:").
func NewUnixAddr(pathWithPrefix string) (*URLAddr, error) {
	socketPath, httpPath, err := unix.SplitUnixURL(pathWithPrefix)
	if err != nil {
		return nil, fmt.Errorf("passed url is not unix socket url: %w", err)
	}

	parsedHTTP, err := url.Parse(httpPath)
	if err != nil {
		return nil, fmt.Errorf("invalid unix http path: %w", err)
	}

	parsedHTTP.Host = unix.SocketPrefix + socketPath

	return &URLAddr{
		url: parsedHTTP,
	}, nil
}

// NewUnixPathAddr returns [URLAddr] for a UNIX socket filesystem path.
func NewUnixPathAddr(path string) *URLAddr {
	if extracted, err := unix.ExtractUnixSocketPath(path); err == nil {
		path = extracted
	}

	u := &url.URL{
		Host: unix.SocketPrefix + path,
		Path: "/",
	}

	return &URLAddr{
		url: u,
	}
}

// URL returns the underlying normalized [*url.URL].
func (a *URLAddr) URL() *url.URL {
	return a.url
}

// Addr returns the "host:port" authority or "unix:///path" address string.
func (a *URLAddr) Addr() string {
	return a.url.Host
}

// ExtractUnixSocketPath extracts the UNIX socket path if the address targets a UNIX socket.
func (a *URLAddr) ExtractUnixSocketPath() (string, error) {
	return unix.ExtractUnixSocketPath(a.Addr())
}

// IsUnix reports whether the address targets a UNIX domain socket.
func (a *URLAddr) IsUnix() bool {
	return unix.IsUnix(a.Addr())
}
