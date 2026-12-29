// Copyright 2026
// license that can be found in the LICENSE file.

package url

import (
	"fmt"
	"net/url"
)

// IsFullAndValid verifies that u specifies a supported scheme ("http", "https", or "unix")
// and a non-empty host (for http/https) or socket path (for unix).
func IsFullAndValid(u *url.URL) error {
	if u == nil {
		return fmt.Errorf("url is nil")
	}

	if u.Scheme == "" {
		return fmt.Errorf("url is not full, missing scheme")
	}

	switch u.Scheme {
	case SchemeHTTP, SchemeHTTPS:
		if u.Host == "" {
			return fmt.Errorf("url is not full, missing host for scheme '%s'", u.Scheme)
		}
		return nil
	case SchemeUnix:
		if u.Path == "" && u.Opaque == "" && u.Host == "" {
			return fmt.Errorf("url is not full, missing socket path for scheme '%s'", u.Scheme)
		}
		return nil
	default:
		return fmt.Errorf("url has invalid scheme '%s'", u.Scheme)
	}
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
