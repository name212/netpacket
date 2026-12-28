package url

import (
	"fmt"
	"net/url"
	"strings"
)

const pathSeparatorSymbol = "/"

// AppendPathSuffix add suffix to base path with checking to no add multiple /
// Warning! Function do not check if base path contains query params
func AppendPathSuffix(base, suffix string) string {
	if suffix == "" {
		return base
	}

	if !strings.HasPrefix(suffix, pathSeparatorSymbol) {
		suffix = pathSeparatorSymbol + suffix
	}

	baseTrimmed := strings.TrimRight(base, pathSeparatorSymbol)
	if baseTrimmed == "" {
		return suffix
	}

	if !strings.HasSuffix(base, suffix) {
		return baseTrimmed + suffix
	}

	return base
}

// AppendPathSuffixURL same as AppendPathSuffix for *url.URL in-place but update u.Path
func AppendPathSuffixURL(u *url.URL, suffix string) {
	u.Path = AppendPathSuffix(u.Path, suffix)
}

// PrependPathPrefix add prefix to base path with checking to no add multiple /
func PrependPathPrefix(base, prefix string) string {
	if prefix == "" {
		return base
	}

	if !strings.HasPrefix(prefix, pathSeparatorSymbol) {
		prefix = pathSeparatorSymbol + prefix
	}

	baseTrimmed := strings.TrimLeft(base, "/")
	if baseTrimmed == "" {
		return prefix
	}

	if !strings.HasPrefix(base, prefix) {
		return fmt.Sprintf("%s%s%s", prefix, pathSeparatorSymbol, baseTrimmed)
	}

	return base
}

// PrependPathPrefixURL same as PrependPathPrefix for *url.URL in-place but update u.Path
func PrependPathPrefixURL(u *url.URL, prefix string) {
	u.Path = PrependPathPrefix(u.Path, prefix)
}
