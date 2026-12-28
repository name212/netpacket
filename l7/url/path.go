// Copyright 2026
// license that can be found in the LICENSE file.

package url

import (
	"net/url"
	"strings"
)

const pathSeparatorSymbol = "/"

func hasTrailingSlash(s string) bool {
	return strings.HasSuffix(s, pathSeparatorSymbol)
}

func withTrailingSlash(s string, keep bool) string {
	if keep && !strings.HasSuffix(s, pathSeparatorSymbol) {
		return s + pathSeparatorSymbol
	}
	return s
}

// AppendPathSuffix adds suffix to base path, ensuring a single leading slash,
// preserving trailing slash, and avoiding duplicate slashes or duplicate trailing segments.
// Warning: does not check if base path contains query params.
func AppendPathSuffix(base, suffix string) string {
	baseTrimmed := strings.Trim(base, pathSeparatorSymbol)
	suffixTrimmed := strings.Trim(suffix, pathSeparatorSymbol)

	if suffixTrimmed == "" {
		if baseTrimmed == "" {
			if hasTrailingSlash(base) || hasTrailingSlash(suffix) {
				return pathSeparatorSymbol
			}
			return ""
		}
		keepSlash := hasTrailingSlash(base) || hasTrailingSlash(suffix)
		return withTrailingSlash(pathSeparatorSymbol+baseTrimmed, keepSlash)
	}

	if baseTrimmed == "" {
		return withTrailingSlash(pathSeparatorSymbol+suffixTrimmed, hasTrailingSlash(suffix))
	}

	if baseTrimmed == suffixTrimmed || strings.HasSuffix(baseTrimmed, pathSeparatorSymbol+suffixTrimmed) {
		keepSlash := hasTrailingSlash(base) || hasTrailingSlash(suffix)
		return withTrailingSlash(pathSeparatorSymbol+baseTrimmed, keepSlash)
	}

	res := pathSeparatorSymbol + baseTrimmed + pathSeparatorSymbol + suffixTrimmed
	return withTrailingSlash(res, hasTrailingSlash(suffix))
}

// AppendPathSuffixURL updates u.Path in-place using AppendPathSuffix.
func AppendPathSuffixURL(u *url.URL, suffix string) {
	if u == nil {
		return
	}
	u.Path = AppendPathSuffix(u.Path, suffix)
	u.RawPath = ""
}

// PrependPathPrefix adds prefix to base path, ensuring a single leading slash,
// preserving trailing slash, and avoiding duplicate slashes or duplicate leading segments.
func PrependPathPrefix(base, prefix string) string {
	baseTrimmed := strings.Trim(base, pathSeparatorSymbol)
	prefixTrimmed := strings.Trim(prefix, pathSeparatorSymbol)

	if prefixTrimmed == "" {
		if baseTrimmed == "" {
			if hasTrailingSlash(base) || hasTrailingSlash(prefix) {
				return pathSeparatorSymbol
			}
			return ""
		}
		return withTrailingSlash(pathSeparatorSymbol+baseTrimmed, hasTrailingSlash(base))
	}

	if baseTrimmed == "" {
		keepSlash := hasTrailingSlash(base) || hasTrailingSlash(prefix)
		return withTrailingSlash(pathSeparatorSymbol+prefixTrimmed, keepSlash)
	}

	if baseTrimmed == prefixTrimmed || strings.HasPrefix(baseTrimmed, prefixTrimmed+pathSeparatorSymbol) {
		return withTrailingSlash(pathSeparatorSymbol+baseTrimmed, hasTrailingSlash(base))
	}

	res := pathSeparatorSymbol + prefixTrimmed + pathSeparatorSymbol + baseTrimmed
	return withTrailingSlash(res, hasTrailingSlash(base))
}

// PrependPathPrefixURL updates u.Path in-place using PrependPathPrefix.
func PrependPathPrefixURL(u *url.URL, prefix string) {
	if u == nil {
		return
	}
	u.Path = PrependPathPrefix(u.Path, prefix)
	u.RawPath = ""
}
