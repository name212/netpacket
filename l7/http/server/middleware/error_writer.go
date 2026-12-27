// Copyright 2026
// license that can be found in the LICENSE file.

package middleware

import (
	"net/http"

	"github.com/name212/netpacket/l7/http/content"
)

// ErrorWriter formats an error message and error into a response payload and [content.ContentType].
type ErrorWriter func(msg string, err error) ([]byte, content.ContentType)

// TextErrorWriter formats msg as a plain-text response body.
func TextErrorWriter(msg string, err error) ([]byte, content.ContentType) {
	return []byte(msg), content.TypeText
}

// SetCtxErrorWriter wraps next to store writer in [CtxServerData] for downstream handlers.
func SetCtxErrorWriter(next http.Handler, writer ErrorWriter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, setErrorWriter(r, writer))
	})
}

func setErrorWriter(r *http.Request, w ErrorWriter) *http.Request {
	if w == nil {
		w = TextErrorWriter
	}

	data, r := getAndSetServerData(r)
	data.errorWriter = w

	return r
}
