// Copyright 2026
// license that can be found in the LICENSE file.

package log

import (
	"log"
	"log/slog"
	"net/http"
)

type (
	// RequestData exposes per-request metadata attached to structured server log entries.
	RequestData interface {
		// IP returns the resolved client IP address.
		IP() string
		// UserID returns the authenticated or extracted user identifier.
		UserID() string
		// RequestID returns the correlation identifier for the request.
		RequestID() string
	}

	// RequestDataConsumer extracts [RequestData] from an incoming [*http.Request].
	RequestDataConsumer func(*http.Request) RequestData

	// LogAttr aliases [slog.Attr] for structured key-value log fields.
	LogAttr = slog.Attr

	// Logger wraps [*slog.Logger] with automatic HTTP request context enrichment.
	// Logger is safe for concurrent use by multiple goroutines.
	Logger struct {
		*slog.Logger
		requestDataConsumer RequestDataConsumer
		noAccess            bool
	}

	logFunc func(string, ...any)
)

// ServerErrorLogger adapts l into a standard library [*log.Logger] at [slog.LevelError] for [http.Server.ErrorLog].
func (l *Logger) ServerErrorLogger() *log.Logger {
	return slog.NewLogLogger(l.Logger.Handler(), slog.LevelError)
}

// Str returns a string [LogAttr] for key and val.
func (l *Logger) Str(key, val string) LogAttr {
	return slog.String(key, val)
}

// Info logs an informational message with optional structured attributes; it is a no-op if l is nil.
func (l *Logger) Info(msg string, attrbs ...any) {
	if l == nil {
		return
	}

	l.Logger.Info(msg, attrbs...)
}

// Error logs msg with err formatted as an error attribute; it is a no-op if l is nil.
func (l *Logger) Error(msg string, err error) {
	if l == nil {
		return
	}

	l.Logger.Error(msg, errorAttrForLog(err))
}

// RequestAttr logs msg at level enriched with request metadata and extra attrs.
func (l *Logger) RequestAttr(level slog.Level, r *http.Request, msg string, attrs ...any) {
	if l == nil {
		return
	}

	l.logRequestAttr(l.getLoggerFunc(level), r, msg, attrs)
}

// Request logs msg at level enriched with request metadata.
func (l *Logger) Request(level slog.Level, r *http.Request, msg string) {
	if l == nil {
		return
	}

	l.logRequest(l.getLoggerFunc(level), r, msg)
}

// RequestDebug logs msg at [slog.LevelDebug] enriched with request metadata.
func (l *Logger) RequestDebug(r *http.Request, msg string) {
	if l == nil {
		return
	}

	l.logRequest(l.Logger.Debug, r, msg)
}

// RequestInfo logs msg at [slog.LevelInfo] enriched with request metadata.
func (l *Logger) RequestInfo(r *http.Request, msg string) {
	if l == nil {
		return
	}

	l.logRequest(l.Logger.Info, r, msg)
}

// RequestWarn logs msg at [slog.LevelWarn] enriched with request metadata.
func (l *Logger) RequestWarn(r *http.Request, msg string) {
	if l == nil {
		return
	}

	l.logRequest(l.Logger.Warn, r, msg)
}

// RequestError logs msg and err at [slog.LevelError] enriched with request metadata.
func (l *Logger) RequestError(r *http.Request, msg string, err error) {
	if l == nil {
		return
	}

	data := l.requestDataConsumer(r)

	l.Logger.Error(
		msg,
		slog.String(SourceAddrAttr, data.IP()),
		slog.String(UserAttr, data.UserID()),
		slog.String(RequestIDAttr, data.RequestID()),
		slog.String(MethodAttr, r.Method),
		slog.String(PathAttr, r.URL.Path),
		slog.String(UserAgentAttr, r.UserAgent()),
		errorAttrForLog(err),
	)
}

// RequestPanic logs a recovered panic error and stack trace enriched with request metadata.
func (l *Logger) RequestPanic(r *http.Request, err error, trace string) {
	if l == nil {
		return
	}

	data := l.requestDataConsumer(r)

	l.Logger.Error(
		PanicMsg,
		slog.String(SourceAddrAttr, data.IP()),
		slog.String(UserAttr, data.UserID()),
		slog.String(RequestIDAttr, data.RequestID()),
		slog.String(MethodAttr, r.Method),
		slog.String(PathAttr, r.URL.Path),
		slog.String(UserAgentAttr, r.UserAgent()),
		panicAttrForLog(err),
		panicTraceAttrForLog(trace),
		errorAttrForLog(err),
	)
}

// RequestErrorSent emits an access log entry for a failed HTTP response unless access logs are disabled.
func (l *Logger) RequestErrorSent(r *http.Request, code, responseLen int) {
	if l == nil {
		return
	}

	if l.noAccess {
		return
	}

	data := l.requestDataConsumer(r)

	l.Logger.Error(
		FailRequestMsg,
		slog.String(SourceAddrAttr, data.IP()),
		slog.String(UserAttr, data.UserID()),
		slog.String(RequestIDAttr, data.RequestID()),
		slog.String(MethodAttr, r.Method),
		slog.String(PathAttr, r.URL.Path),
		slog.String(UserAgentAttr, r.UserAgent()),
		slog.Int(ResponseLenAttr, responseLen),
		slog.Int(StatusCodeAttr, code),
	)
}

// RequestOKSent emits an access log entry for a successful HTTP response unless access logs are disabled.
func (l *Logger) RequestOKSent(r *http.Request, code, responseLen int) {
	if l == nil {
		return
	}

	if l.noAccess {
		return
	}

	data := l.requestDataConsumer(r)

	l.Logger.Info(
		OKRequestMsg,
		slog.String(SourceAddrAttr, data.IP()),
		slog.String(UserAttr, data.UserID()),
		slog.String(RequestIDAttr, data.RequestID()),
		slog.String(MethodAttr, r.Method),
		slog.String(PathAttr, r.URL.Path),
		slog.String(UserAgentAttr, r.UserAgent()),
		slog.Int(ResponseLenAttr, responseLen),
		slog.Int(StatusCodeAttr, code),
	)
}

func (l *Logger) getLoggerFunc(level slog.Level) logFunc {
	var logger logFunc

	switch level {
	case slog.LevelInfo:
		logger = l.Logger.Info
	case slog.LevelDebug:
		logger = l.Logger.Debug
	case slog.LevelWarn:
		logger = l.Logger.Warn
	case slog.LevelError:
		logger = l.Logger.Error
	default:
		logger = l.Logger.Info
	}

	return logger
}

func (l *Logger) logRequestAttr(logger logFunc, r *http.Request, msg string, attrs []any) {
	if l == nil {
		return
	}

	data := l.requestDataConsumer(r)

	if len(attrs) > 0 {
		attrs = append(
			attrs,
			slog.String(SourceAddrAttr, data.IP()),
			slog.String(UserAttr, data.UserID()),
			slog.String(RequestIDAttr, data.RequestID()),
			slog.String(MethodAttr, r.Method),
			slog.String(PathAttr, r.URL.Path),
			slog.String(UserAgentAttr, r.UserAgent()),
		)

		logger(
			msg,
			attrs...,
		)

		return
	}

	l.logRequest(logger, r, msg)
}

func (l *Logger) logRequest(logger logFunc, r *http.Request, msg string) {
	data := l.requestDataConsumer(r)

	logger(
		msg,
		slog.String(SourceAddrAttr, data.IP()),
		slog.String(UserAttr, data.UserID()),
		slog.String(RequestIDAttr, data.RequestID()),
		slog.String(MethodAttr, r.Method),
		slog.String(PathAttr, r.URL.Path),
		slog.String(UserAgentAttr, r.UserAgent()),
	)
}
