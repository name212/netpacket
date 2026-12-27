// Copyright 2026
// license that can be found in the LICENSE file.

package middleware

import (
	"net/http"

	"github.com/name212/netpacket/l7/http/server/log"
)

// GeneralParams provides the base logger and error writer dependencies for request context initialization.
type GeneralParams interface {
	// ErrorWriter returns the error response serializer.
	ErrorWriter() ErrorWriter
	// Logger returns the server logger.
	Logger() *log.Logger
}

// UserParams provides user identification and request ID generation settings.
type UserParams interface {
	// UserIDConsumer returns the function used to extract the caller's user ID.
	UserIDConsumer() UserIDConsumer
	// RequestIDLen returns the character length for generated request IDs.
	RequestIDLen() int
}

// AllParams combines [GeneralParams] and [UserParams].
type AllParams interface {
	GeneralParams
	UserParams
}

// SetGeneralCtxParamsOnly attaches the logger and error writer from params onto r's context.
func SetGeneralCtxParamsOnly(r *http.Request, params GeneralParams) *http.Request {
	return setErrorWriter(setLogger(r, params.Logger()), params.ErrorWriter())
}

// SetAllGeneralCtxAllParamsOnly populates logger, error writer, request ID, client IP, and user ID on r, returning nil if user extraction fails.
func SetAllGeneralCtxAllParamsOnly(w http.ResponseWriter, r *http.Request, params AllParams) *http.Request {
	r = SetGeneralCtxParamsOnly(r, params)
	return setUserID(
		w,
		setIP(
			setRequestID(r, params.RequestIDLen()),
		),
		params.UserIDConsumer(),
	)
}

// SetGeneralCtxParams returns an [http.Handler] that initializes [GeneralParams] in the request context before invoking next.
func SetGeneralCtxParams(r *http.Request, params GeneralParams, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r = SetGeneralCtxParamsOnly(r, params); r != nil {
			next.ServeHTTP(w, r)
		}
	})
}

// SetAllGeneralCtxParams returns an [http.Handler] that initializes [AllParams] in the request context before invoking next.
func SetAllGeneralCtxParams(w http.ResponseWriter, r *http.Request, params AllParams, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r = SetAllGeneralCtxAllParamsOnly(w, r, params); r != nil {
			next.ServeHTTP(w, r)
		}
	})
}
