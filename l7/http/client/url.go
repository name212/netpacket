// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"fmt"
	"net/url"
)

func DummyURLPreparator(u *url.URL) *url.URL {
	return u
}

func IsFullAndValid(u *url.URL) error {
	hasScheme := false
	invalidScheme := false
	hasHost := false

	if u.Scheme == "" {
		hasScheme = true
	} else {
		if u.Scheme != schemeHTTP && u.Scheme != schemeHTTPS {
			invalidScheme = true
		}
	}

	if u.Host == "" {
		hasHost = true
	}

	if hasHost || hasScheme || invalidScheme {
		return fmt.Errorf("url is not full, has scheme %v, invalid scheme %v, has host %v", hasScheme, invalidScheme, hasHost)
	}

	return nil
}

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
