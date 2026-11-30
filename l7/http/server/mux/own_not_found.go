// Copyright 2026
// license that can be found in the LICENSE file.

package mux

import (
	"net/http"

	"github.com/name212/netpacket/l7/http/server/response"
)

var _ http.Handler = &OwnNotFoundHandler{}

type OwnNotFoundHandler struct {
	mux *http.ServeMux
}

func NewWithOwnNotFoundHandler() *OwnNotFoundHandler {
	return &OwnNotFoundHandler{
		mux: http.NewServeMux(),
	}
}

func (o *OwnNotFoundHandler) Mux() *http.ServeMux {
	return o.mux
}

func (o *OwnNotFoundHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h, path := o.mux.Handler(r)
	if path == "" {
		response.NotFound(w, r)
		return
	}

	h.ServeHTTP(w, r)
}
