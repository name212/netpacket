// Copyright 2026
// license that can be found in the LICENSE file.

package middleware

import (
	"context"
	"net/http"

	"github.com/name212/netpacket/l7/http/server/log"
)

type ctxDataKeyT string

const ctxDataKey ctxDataKeyT = "server-data"

// UnknownVal is the fallback value returned when client IP, user ID, or request ID is unavailable.
const UnknownVal = "unknown"

// CtxServerData stores per-request server metadata inside [http.Request.Context].
type CtxServerData struct {
	ip          string
	userID      string
	requestID   string
	errorWriter ErrorWriter
	logger      *log.Logger
}

// GetServerData retrieves [*CtxServerData] from r's context, returning nil if not present.
func GetServerData(r *http.Request) (*CtxServerData, *http.Request) {
	anyData := r.Context().Value(ctxDataKey)
	if data, ok := anyData.(*CtxServerData); ok {
		return data, r
	}

	return nil, r
}

func getAndSetServerData(r *http.Request) (*CtxServerData, *http.Request) {
	var data *CtxServerData
	data, r = GetServerData(r)
	if data != nil {
		return data, r
	}

	data = &CtxServerData{}

	r = r.WithContext(
		context.WithValue(r.Context(), ctxDataKey, data),
	)

	return data, r
}

// IP returns the resolved client IP address, or [UnknownVal] if d is nil.
func (d *CtxServerData) IP() string {
	if d == nil {
		return UnknownVal
	}

	return d.ip
}

// UserID returns the resolved user identifier, or [UnknownVal] if d is nil.
func (d *CtxServerData) UserID() string {
	if d == nil {
		return UnknownVal
	}

	return d.userID
}

// ErrorWriter returns the configured [ErrorWriter], defaulting to [TextErrorWriter].
func (d *CtxServerData) ErrorWriter() ErrorWriter {
	res := TextErrorWriter

	if d != nil && d.errorWriter != nil {
		res = d.errorWriter
	}

	return res
}

// Logger returns the request-scoped [*log.Logger], falling back to the default server logger.
func (d *CtxServerData) Logger() *log.Logger {
	if d == nil || d.logger == nil {
		return log.GetLogger(log.DefaultLoggerBind)
	}

	return d.logger
}

// RequestID returns the request correlation ID, or [UnknownVal] if unset.
func (d *CtxServerData) RequestID() string {
	if d == nil || d.requestID == "" {
		return UnknownVal
	}

	return d.requestID
}
