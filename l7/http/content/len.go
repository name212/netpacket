// Copyright 2026
// license that can be found in the LICENSE file.

package content

import (
	"fmt"
	"net/http"
	"strconv"
)

// LenHeader is the canonical HTTP Content-Length header name.
const (
	LenHeader = "Content-Length"
)

// Sentinel errors returned when parsing Content-Length headers.
var (
	ErrInvalidLen = fmt.Errorf("invalid len")
	ErrNoLen      = fmt.Errorf("no len")
)

// LenStr returns the raw Content-Length header string from r, or empty string if absent.
func LenStr(r *http.Response) string {
	if r == nil || len(r.Header) == 0 {
		return ""
	}

	return r.Header.Get(LenHeader)
}

// Len parses the Content-Length header from r as T, returning 0 if missing or invalid.
func Len[T int | int64](r *http.Response) T {
	l, _ := parseLen(LenStr(r))
	return T(l)
}

// LenRequired parses and validates a positive Content-Length header from r.
func LenRequired[T int | int64](r *http.Response) (T, error) {
	l, err := parseLen(LenStr(r))
	return T(l), err
}

// Len32 returns the Content-Length of r as an int, or 0 if missing or invalid.
func Len32(r *http.Response) int {
	return Len[int](r)
}

// Len32Required parses and validates a positive Content-Length from r as an int.
func Len32Required(r *http.Response) (int, error) {
	return LenRequired[int](r)
}

// Len64 returns the Content-Length of r as an int64, or 0 if missing or invalid.
func Len64(r *http.Response) int64 {
	return Len[int64](r)
}

// Len64Required parses and validates a positive Content-Length from r as an int64.
func Len64Required(r *http.Response) (int64, error) {
	return LenRequired[int64](r)
}

// SetLenHeader writes the Content-Length header to w (clamping negative values to 0).
func SetLenHeader[T int | int64](w http.ResponseWriter, l T) {
	if l < 0 {
		l = 0
	}

	w.Header().Add(LenHeader, fmt.Sprintf("%d", l))
}

// AppendLenHeader writes the Content-Length header into dest (clamping negative values to 0).
func AppendLenHeader[T int | int64](dest map[string]string, l T) {
	if l < 0 {
		l = 0
	}
	dest[LenHeader] = fmt.Sprintf("%d", l)
}

func parseLen(lStr string) (int64, error) {
	if lStr == "" {
		return 0, fmt.Errorf("no content len %w", ErrInvalidLen)
	}

	l, err := strconv.ParseInt(lStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("cannot parse content len %w: %w", ErrInvalidLen, err)
	}

	if l == 0 {
		return 0, ErrNoLen
	}

	if l < 0 {
		return 0, fmt.Errorf("%w negative content len", ErrInvalidLen)
	}

	return l, nil
}
