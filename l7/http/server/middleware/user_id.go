// Copyright 2026
// license that can be found in the LICENSE file.

package middleware

import (
	"net/http"

	"github.com/name212/netpacket/l7/http/content"
)

// Default header name and error message used for extracting user identity.
const (
	UserIDHeader      = "X-User-ID"
	NotFoundUserIDMsg = "cannot extract user id"
)

// UserIDConsumer extracts a user identifier from r or returns an error to reject the request with 403 Forbidden.
type UserIDConsumer func(*http.Request) (string, error)

// SetCtxUserID wraps next to extract a user ID using consumer (defaulting to [ReadUserNameFromHeader]) and abort with 403 on error.
func SetCtxUserID(next http.Handler, consumer ...UserIDConsumer) http.Handler {
	c := getUserIDConsumer(consumer)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r = setUserID(w, r, c); r != nil {
			next.ServeHTTP(w, r)
		}
	})
}

func getUserIDConsumer(consumer []UserIDConsumer) UserIDConsumer {
	c := ReadUserNameFromHeader
	if len(consumer) > 0 && consumer[0] != nil {
		c = consumer[0]
	}

	return c
}

func setUserID(w http.ResponseWriter, r *http.Request, c UserIDConsumer) *http.Request {
	data, r := getAndSetServerData(r)

	id, err := c(r)
	if err != nil {
		logger := data.Logger()

		logger.RequestError(r, NotFoundUserIDMsg, err)

		l := 0

		if r.Method != http.MethodHead {
			out, ct := data.ErrorWriter()(NotFoundUserIDMsg, err)

			l = len(out)

			w.Header().Add(content.ContentTypeHeader, ct)

			w.WriteHeader(http.StatusForbidden)

			if _, errW := w.Write(out); errW != nil {
				logger.RequestError(r, "cannot write not found user id response or user not allowed to request", nil)
			}
		} else {
			w.WriteHeader(http.StatusForbidden)
		}

		logger.RequestErrorSent(r, http.StatusForbidden, l)

		return nil
	}

	data.userID = id
	return r
}

// ReadUserNameFromHeader reads [UserIDHeader] from r, returning [UnknownVal] when the header is empty.
func ReadUserNameFromHeader(r *http.Request) (string, error) {
	res := r.Header.Get(UserIDHeader)
	if res == "" {
		res = UnknownVal
	}

	return res, nil
}
