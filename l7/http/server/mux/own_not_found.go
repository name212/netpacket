// Copyright 2026
// license that can be found in the LICENSE file.

package mux

import (
	"net/http"

	"github.com/name212/netpacket/l7/http/server/response"
)

var _ http.Handler = &OwnNotFoundHandler{}

// OwnNotFoundHandler wraps [http.ServeMux] and delegates unmatched routes to [response.NotFound].
type OwnNotFoundHandler struct {
	mux *http.ServeMux
}

// NewWithOwnNotFoundHandler creates a new [OwnNotFoundHandler] backed by an empty [http.ServeMux].
func NewWithOwnNotFoundHandler() *OwnNotFoundHandler {
	return &OwnNotFoundHandler{
		mux: http.NewServeMux(),
	}
}

// Mux returns the underlying [http.ServeMux] for registering route handlers.
func (o *OwnNotFoundHandler) Mux() *http.ServeMux {
	return o.mux
}

// ServeHTTP dispatches r to a matching mux handler or writes a 404 response via [response.NotFound].
func (o *OwnNotFoundHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h, path := o.mux.Handler(r)
	if path == "" {
		response.NotFound(w, r)
		return
	}

	h.ServeHTTP(w, r)
}
