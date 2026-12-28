// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"net/url"

	l7url "github.com/name212/netpacket/l7/url"
)

// DummyURLPreparator returns u unmodified.
func DummyURLPreparator(u *url.URL) *url.URL {
	return u
}

// IsFullAndValid verifies that u specifies a non-empty host and an "http" or "https" scheme.
//
// Deprecated: use l7/url.IsFullAndValid
func IsFullAndValid(u *url.URL) error {
	return l7url.IsFullAndValid(u)
}

// GetFullPathFromURL returns u's path combined with any raw query string and fragment.
//
// Deprecated: use l7/url.GetFullPathFromURL
func GetFullPathFromURL(u *url.URL) string {
	return l7url.GetFullPathFromURL(u)
}
