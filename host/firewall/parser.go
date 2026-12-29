// Copyright 2026
// license that can be found in the LICENSE file.

package firewall

import (
	"bufio"
	"fmt"
	"io"
	"net/netip"
	"strings"
)

const (
	// maxElementLineLen bounds per-line memory usage when scanning untrusted or large IP set files.
	maxElementLineLen = 1024 * 1024
)

// parseElementsSet parses an nftables `elements = { ... }` definition with `#` comments from r,
// validating every entry against family and returning canonical CIDR strings.
func parseElementsSet(r io.Reader, family IPFamily) ([]string, error) {
	if r == nil {
		return nil, fmt.Errorf("%w: reader is nil", ErrInvalidIPSet)
	}

	if !family.IsValid() {
		return nil, fmt.Errorf("%w: invalid IP family %d", ErrInvalidIPSet, family)
	}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), maxElementLineLen)

	var headerBuf strings.Builder
	foundOpen := false
	foundClose := false

	seen := make(map[netip.Prefix]struct{})
	var result []string

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := stripComment(scanner.Text())
		if line == "" {
			continue
		}

		if foundClose {
			return nil, fmt.Errorf("%w: unexpected trailing tokens at line %d", ErrInvalidIPSet, lineNum)
		}

		if !foundOpen {
			openIdx := strings.IndexByte(line, '{')
			if openIdx == -1 {
				headerBuf.WriteString(line)
				headerBuf.WriteByte(' ')
				continue
			}

			headerBuf.WriteString(line[:openIdx])
			if err := validateElementsHeader(headerBuf.String()); err != nil {
				return nil, fmt.Errorf("%w: line %d: %w", ErrInvalidIPSet, lineNum, err)
			}

			foundOpen = true
			line = strings.TrimSpace(line[openIdx+1:])
			if line == "" {
				continue
			}
		}

		if closeIdx := strings.IndexByte(line, '}'); closeIdx != -1 {
			after := strings.TrimSpace(line[closeIdx+1:])
			if after != "" && after != ";" {
				return nil, fmt.Errorf("%w: unexpected trailing tokens after '}' at line %d", ErrInvalidIPSet, lineNum)
			}

			bodyPart := strings.TrimSpace(line[:closeIdx])
			if bodyPart != "" {
				var err error
				result, err = appendParsedTokens(result, seen, bodyPart, family, lineNum)
				if err != nil {
					return nil, err
				}
			}

			foundClose = true
			continue
		}

		var err error
		result, err = appendParsedTokens(result, seen, line, family, lineNum)
		if err != nil {
			return nil, err
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%w: read elements: %w", ErrInvalidIPSet, err)
	}

	if !foundOpen {
		return nil, fmt.Errorf("%w: missing 'elements = {' header", ErrInvalidIPSet)
	}

	if !foundClose {
		return nil, fmt.Errorf("%w: missing closing '}'", ErrInvalidIPSet)
	}

	return result, nil
}

func stripComment(line string) string {
	if idx := strings.IndexByte(line, '#'); idx != -1 {
		line = line[:idx]
	}

	return strings.TrimSpace(line)
}

func validateElementsHeader(header string) error {
	fields := strings.Fields(strings.ReplaceAll(header, "=", " = "))
	if len(fields) != 2 || fields[0] != "elements" || fields[1] != "=" {
		return fmt.Errorf("expected 'elements = {' header, got %q", strings.TrimSpace(header))
	}

	return nil
}

func appendParsedTokens(
	dst []string,
	seen map[netip.Prefix]struct{},
	segment string,
	family IPFamily,
	lineNum int,
) ([]string, error) {
	parts := strings.Split(segment, ",")
	for _, raw := range parts {
		tok := strings.TrimSpace(raw)
		if tok == "" {
			continue
		}

		prefix, err := parseElementPrefix(tok, family)
		if err != nil {
			return nil, fmt.Errorf("%w: line %d: %w", ErrInvalidIPSet, lineNum, err)
		}

		if _, exists := seen[prefix]; exists {
			continue
		}

		seen[prefix] = struct{}{}
		dst = append(dst, prefix.String())
	}

	return dst, nil
}

func parseElementPrefix(token string, family IPFamily) (netip.Prefix, error) {
	var pfx netip.Prefix

	if strings.Contains(token, "/") {
		parsed, err := netip.ParsePrefix(token)
		if err != nil {
			return netip.Prefix{}, fmt.Errorf("invalid CIDR '%s': %w", token, err)
		}
		pfx = parsed.Masked()
	} else {
		addr, err := netip.ParseAddr(token)
		if err != nil {
			return netip.Prefix{}, fmt.Errorf("invalid IP address '%s': %w", token, err)
		}
		unmapped := addr.Unmap()
		pfx = netip.PrefixFrom(unmapped, unmapped.BitLen())
	}

	addr := pfx.Addr()
	if addr.Is4In6() {
		return netip.Prefix{}, fmt.Errorf("IPv4-mapped IPv6 address '%s' is not allowed", token)
	}

	switch family {
	case IPFamilyV4:
		if !addr.Is4() {
			return netip.Prefix{}, fmt.Errorf("expected IPv4 element, got '%s'", token)
		}
	case IPFamilyV6:
		if !addr.Is6() {
			return netip.Prefix{}, fmt.Errorf("expected IPv6 element, got '%s'", token)
		}
	}

	return pfx, nil
}
