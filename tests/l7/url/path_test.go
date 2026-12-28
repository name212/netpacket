// Copyright 2026
// license that can be found in the LICENSE file.

package path_test

import (
	"net/url"
	"testing"

	l7url "github.com/name212/netpacket/l7/url"
)

func TestAppendPathSuffix(t *testing.T) {
	tests := []struct {
		name   string
		base   string
		suffix string
		want   string
	}{
		{name: "basic", base: "/api", suffix: "v1", want: "/api/v1"},
		{name: "preserve suffix trailing slash", base: "/api", suffix: "v1/", want: "/api/v1/"},
		{name: "drop base trailing slash when suffix has none", base: "/api/", suffix: "v1", want: "/api/v1"},
		{name: "multiple slashes collapsed with trailing", base: "///api///", suffix: "///v1///", want: "/api/v1/"},
		{name: "no leading slash in base", base: "api", suffix: "v1/", want: "/api/v1/"},
		{name: "idempotent without trailing slash", base: "/api/v1", suffix: "v1", want: "/api/v1"},
		{name: "idempotent preserves base trailing slash", base: "/api/v1/", suffix: "v1", want: "/api/v1/"},
		{name: "idempotent preserves suffix trailing slash", base: "/api/v1", suffix: "v1/", want: "/api/v1/"},
		{name: "idempotent multi segment", base: "/api/v1/", suffix: "api/v1", want: "/api/v1/"},
		{name: "partial segment name not matched", base: "/users/admin", suffix: "min", want: "/users/admin/min"},
		{name: "empty suffix preserves base trailing slash", base: "/api/", suffix: "", want: "/api/"},
		{name: "empty suffix without trailing slash", base: "/api", suffix: "", want: "/api"},
		{name: "slash suffix adds trailing slash", base: "/api", suffix: "/", want: "/api/"},
		{name: "empty base with suffix", base: "", suffix: "v1", want: "/v1"},
		{name: "empty base with trailing slash suffix", base: "", suffix: "v1/", want: "/v1/"},
		{name: "slash base with suffix", base: "/", suffix: "v1", want: "/v1"},
		{name: "both empty", base: "", suffix: "", want: ""},
		{name: "root base empty suffix", base: "/", suffix: "", want: "/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := l7url.AppendPathSuffix(tt.base, tt.suffix); got != tt.want {
				t.Errorf("AppendPathSuffix(%q, %q) = %q, want %q", tt.base, tt.suffix, got, tt.want)
			}
		})
	}
}

func TestPrependPathPrefix(t *testing.T) {
	tests := []struct {
		name   string
		base   string
		prefix string
		want   string
	}{
		{name: "basic", base: "/users", prefix: "v1", want: "/v1/users"},
		{name: "preserve base trailing slash", base: "/users/", prefix: "v1", want: "/v1/users/"},
		{name: "ignore prefix trailing slash when base non-empty", base: "/users", prefix: "v1/", want: "/v1/users"},
		{name: "multiple slashes collapsed with trailing", base: "///users///", prefix: "///v1///", want: "/v1/users/"},
		{name: "no leading slash in base", base: "users/", prefix: "v1", want: "/v1/users/"},
		{name: "idempotent without trailing slash", base: "/v1/users", prefix: "v1", want: "/v1/users"},
		{name: "idempotent preserves base trailing slash", base: "/v1/users/", prefix: "v1", want: "/v1/users/"},
		{name: "idempotent multi segment", base: "/api/v1/users/", prefix: "api/v1", want: "/api/v1/users/"},
		{name: "partial segment name not matched", base: "/v10/users/", prefix: "v1", want: "/v1/v10/users/"},
		{name: "empty prefix preserves base trailing slash", base: "/users/", prefix: "", want: "/users/"},
		{name: "empty prefix without trailing slash", base: "/users", prefix: "", want: "/users"},
		{name: "slash prefix preserves base trailing slash", base: "users/", prefix: "/", want: "/users/"},
		{name: "empty base with prefix", base: "", prefix: "v1", want: "/v1"},
		{name: "empty base with trailing slash prefix", base: "", prefix: "v1/", want: "/v1/"},
		{name: "slash base with prefix", base: "/", prefix: "v1", want: "/v1/"},
		{name: "both empty", base: "", prefix: "", want: ""},
		{name: "root base empty prefix", base: "/", prefix: "", want: "/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := l7url.PrependPathPrefix(tt.base, tt.prefix); got != tt.want {
				t.Errorf("PrependPathPrefix(%q, %q) = %q, want %q", tt.base, tt.prefix, got, tt.want)
			}
		})
	}
}

func TestURLHelpers(t *testing.T) {
	u, err := url.Parse("https://example.com")
	if err != nil {
		t.Fatal(err)
	}

	l7url.PrependPathPrefixURL(u, "v1")
	l7url.AppendPathSuffixURL(u, "profile/")

	if want := u.Scheme + "://" + u.Host + "/v1/profile/"; u.String() != want {
		t.Errorf("got %q, want %q", u.String(), want)
	}

	// nil safety check
	l7url.PrependPathPrefixURL(nil, "v1")
	l7url.AppendPathSuffixURL(nil, "profile")
}
