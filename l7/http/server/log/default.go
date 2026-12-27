// Copyright 2026
// license that can be found in the LICENSE file.

package log

import "log/slog"

// ErrorDefault logs msg and err using the package-level default [slog] logger.
func ErrorDefault(msg string, err error) {
	slog.Error(
		msg,
		errorAttrForLog(err),
	)
}

// PanicDefault logs a recovered server panic and stack trace using the default [slog] logger.
func PanicDefault(err error, trace string, bindAddr string) {
	slog.Error(
		PanicMsg,
		panicAttrForLog(err),
		panicTraceAttrForLog(trace),
		errorAttrForLog(err),
	)
}
