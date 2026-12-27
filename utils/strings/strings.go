// Copyright 2026
// license that can be found in the LICENSE file.

package strings

import (
	"fmt"
	"strings"
)

// FmtLn formats args according to format specifier f and appends a trailing newline.
func FmtLn(f string, args ...any) string {
	f += "\n"
	return fmt.Sprintf(f, args...)
}

// FmtLnWithTabPrefix formats args according to format specifier f with a leading tab and a trailing newline.
func FmtLnWithTabPrefix(f string, args ...any) string {
	f = tabsStr(1) + f + "\n"
	return fmt.Sprintf(f, args...)
}

// FmtWithTabPrefix formats args according to format specifier f with a leading tab.
func FmtWithTabPrefix(f string, args ...any) string {
	f = tabsStr(1) + f
	return fmt.Sprintf(f, args...)
}

// ShiftOnTabs indents every line in s by tabsCount leading tab characters.
// If s ends with a newline, the trailing newline is preserved without adding extra tabs after it.
func ShiftOnTabs(s string, tabsCount int) string {
	tabs := tabsStr(tabsCount)
	lnWithTabs := fmt.Sprintf("\n%s", tabs)
	res := strings.ReplaceAll(s, "\n", lnWithTabs)
	if strings.HasSuffix(res, lnWithTabs) {
		res = fmt.Sprintf("%s\n", strings.TrimSuffix(res, lnWithTabs))
	}

	return tabs + res
}

// BytesToHexWithWrap formats data as space-separated uppercase hexadecimal bytes (for example, "0xFF 0x00"),
// wrapping lines every lineLen bytes.
// If data is empty, it returns an empty string; if lineLen is less than 1, all bytes are placed on a single line.
func BytesToHexWithWrap(data []byte, lineLen int) string {
	dataLen := len(data)
	if dataLen == 0 {
		return ""
	}

	formatLine := func(line []byte) string {
		lineBuilder := strings.Builder{}

		// 4 char for byte representation like 0xAA
		// and spaces between bytes representation
		lineBuilder.Grow(lineLen*4 + len(data))

		for _, ch := range line {
			lineBuilder.WriteString(fmt.Sprintf("0x%02X ", ch)) //nolint:staticcheck
		}

		return strings.TrimSuffix(lineBuilder.String(), " ")
	}

	if lineLen < 1 || dataLen <= lineLen {
		return formatLine(data)
	}

	b := strings.Builder{}
	// 4 char for byte representation like 0xAA and space separator plus new line
	// it is approximately
	b.Grow(dataLen * 6)

	d := data
	for len(d) >= lineLen {
		b.WriteString(formatLine(d[0:lineLen]))
		b.WriteString("\n")
		d = d[lineLen:]
	}

	if len(d) > 0 {
		b.WriteString(formatLine(d))
	}

	return strings.TrimSuffix(b.String(), "\n")
}

func tabsStr(count int) string {
	return strings.Repeat("\t", count)
}
