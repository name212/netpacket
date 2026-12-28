// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"fmt"
	"net"
	"net/url"
	"strings"

	l7url "github.com/name212/netpacket/l7/url"
	"github.com/name212/netpacket/l7/params/unix"
)

var _ Addr = &URLAddr{}

// URLAddr adapts a [*url.URL] to implement [Addr], supplying default ports (80 or 443) when omitted.
type URLAddr struct {
	url *url.URL
}

// NewURLAddr validates u, normalizes missing ports based on scheme, and returns a [URLAddr].
func NewURLAddr(u *url.URL) (*URLAddr, error) {
	if u == nil {
		return nil, fmt.Errorf("passed nil url to NewURLAddr")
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

// NewURLStrAddr parse u as URL, normalizes missing ports based on scheme, and returns a [URLAddr].
func NewURLStrAddr(u string) (*URLAddr, error) {
	parsed, err := url.Parse(u)
	if err != nil {
		return nil, fmt.Errorf("cannot parse url for URLAddr: %w", err)
	}

	return NewURLAddr(parsed)
}

// NewUnixAddr returns URLAddr for unix socket
func NewUnixAddr(pathWithPrefix string) (*URLAddr, error) {
	if !unix.IsUnix(pathWithPrefix) {
		return nil, fmt.Errorf("passed url is not unix socket url")
	}

	u := &url.URL{
		Host: pathWithPrefix,
	}

	return &URLAddr{
		url: u,
	}, nil
}

// NewUnixAddr returns URLAddr for unix socket
func NewUnixPathAddr(path string) *URLAddr {
	if !unix.IsUnix(path) {
		path = unix.SocketPrefix + path
	}

	u := &url.URL{
		Host: path,
	}

	return &URLAddr{
		url: u,
	}
}

// URL returns the underlying normalized [*url.URL].
func (a *URLAddr) URL() *url.URL {
	return a.url
}

// Addr returns the "host:port" authority of the URL.
func (a *URLAddr) Addr() string {
	return a.url.Host
}

// ExtractUnixSocketPath extracts the UNIX socket path if the host uses a "unix:" prefix.
func (a *URLAddr) ExtractUnixSocketPath() (string, error) {
	return unix.ExtractUnixSocketPath(a.Addr())
}

// IsUnix reports whether the address targets a UNIX domain socket.
func (a *URLAddr) IsUnix() bool {
	return unix.IsUnix(a.Addr())
}
