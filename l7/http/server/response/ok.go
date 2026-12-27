// Copyright 2026
// license that can be found in the LICENSE file.

package response

import (
	"fmt"
	"net/http"

	"github.com/name212/netpacket/l7/http/content"
	"github.com/name212/netpacket/l7/http/server/middleware"
)

// OKWithStatus writes headers, sets Content-Type to text/plain if absent and response is non-empty, writes code and response body, and logs completion.
func OKWithStatus(w http.ResponseWriter, r *http.Request, code int, response []byte, headers ...Headers) {
	writeOK(w, r, code, response, headers)
}

// OK writes a 200 OK response with body response and optional headers.
func OK(w http.ResponseWriter, r *http.Request, response []byte, headers ...Headers) {
	writeOK(w, r, http.StatusOK, response, headers)
}

// Created writes a 201 Created response with body response and optional headers.
func Created(w http.ResponseWriter, r *http.Request, response []byte, headers ...Headers) {
	writeOK(w, r, http.StatusCreated, response, headers)
}

// Accepted writes a 202 Accepted response with body response and optional headers.
func Accepted(w http.ResponseWriter, r *http.Request, response []byte, headers ...Headers) {
	writeOK(w, r, http.StatusAccepted, response, headers)
}

func writeOK(w http.ResponseWriter, r *http.Request, code int, response []byte, headers []Headers) {
	data, r := middleware.GetServerData(r)

	logger := data.Logger()

	lenR := len(response)

	ct := setHeaders(w, headers, lenR)

	if lenR > 0 && ct == content.TypeNo {
		content.SetTypeHeader(w, content.TypeText)
	}

	w.WriteHeader(code)

	if lenR > 0 {
		if _, errW := w.Write(response); errW != nil {
			logger.RequestError(
				r,
				fmt.Sprintf("cannot write ok response with code %d", code),
				errW,
			)
		}
	}

	logger.RequestOKSent(r, code, len(response))
}
