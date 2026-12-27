// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"fmt"
	"net/url"
)

// DummyURLPreparator returns u unmodified.
func DummyURLPreparator(u *url.URL) *url.URL {
	return u
}

// IsFullAndValid verifies that u specifies a non-empty host and an "http" or "https" scheme.
func IsFullAndValid(u *url.URL) error {
	hasScheme := false
	invalidScheme := false
	hasHost := false

	if u.Scheme == "" {
		hasScheme = true
	} else if u.Scheme != schemeHTTP && u.Scheme != schemeHTTPS {
		invalidScheme = true
	}

	if u.Host == "" {
		hasHost = true
	}

	if hasHost || hasScheme || invalidScheme {
		return fmt.Errorf("url is not full, has scheme %v, invalid scheme %v, has host %v", hasScheme, invalidScheme, hasHost)
	}

	return nil
}

// GetFullPathFromURL returns u's path combined with any raw query string and fragment.
func GetFullPathFromURL(u *url.URL) string {
	res := u.Path

	if u.RawQuery != "" {
		res = fmt.Sprintf("%s?%s", res, u.RawQuery)
	}

	if u.Fragment != "" {
		res = fmt.Sprintf("%s#%s", res, u.Fragment)
	}

	return res
}
