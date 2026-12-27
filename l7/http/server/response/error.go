// Copyright 2026
// license that can be found in the LICENSE file.

package response

import (
	"fmt"
	"net/http"

	"github.com/name212/netpacket/l7/http/content"
	"github.com/name212/netpacket/l7/http/server/log"
	"github.com/name212/netpacket/l7/http/server/middleware"
)

// Standard error messages and internal log failure messages used by response writers.
const (
	NotFoundMsg = "not found"
	PanicMsg    = "internal server error"

	LogMsgErrWriteErrorResponse   = "cannot write error response"
	LogMsgErrWriteNotFondResponse = "cannot write not found response"
	LogMsgErrWritePanicResponse   = "cannot write panic response"
)

// ErrNotFound is the sentinel error logged when [NotFound] writes a 404 response.
var (
	ErrNotFound = fmt.Errorf("%s", NotFoundMsg)
)

// Error logs err for request r, formats and writes the error body with HTTP status code using the context [middleware.ErrorWriter], and records the sent response.
func Error(w http.ResponseWriter, r *http.Request, code int, msg string, err error) {
	data, r := middleware.GetServerData(r)

	logger := data.Logger()

	logger.RequestError(r, msg, err)

	l, errW := writeErrorContent(w, r, data, msg, err, code)
	if errW != nil {
		logger.RequestError(r, LogMsgErrWriteErrorResponse, errW)
	}

	logger.RequestErrorSent(r, code, l)
}

// NotFound writes a 404 Not Found error response for r.
func NotFound(w http.ResponseWriter, r *http.Request) {
	Error(w, r, http.StatusNotFound, NotFoundMsg, ErrNotFound)
}

// InternalError writes a 500 Internal Server Error response with msg and err.
func InternalError(w http.ResponseWriter, r *http.Request, msg string, err error) {
	Error(w, r, http.StatusInternalServerError, msg, err)
}

// Panic writes a 500 Internal Server Error response when recovering from a handler panic.
func Panic(w http.ResponseWriter, r *http.Request, err error) {
	data, r := middleware.GetServerData(r)

	_, errW := writeErrorContent(w, r, data, PanicMsg, err, http.StatusInternalServerError)

	if errW != nil {
		logger := data.Logger()

		if logger != nil {
			logger.RequestError(r, LogMsgErrWritePanicResponse, errW)
			return
		}
		log.ErrorDefault(LogMsgErrWritePanicResponse, errW)
	}
}

// LogInternalError logs an internal error for r without writing to the [http.ResponseWriter].
func LogInternalError(w http.ResponseWriter, r *http.Request, msg string, err error) {
	data, r := middleware.GetServerData(r)

	logger := data.Logger()

	logger.RequestError(r, msg, err)
}

func getErrorContent(w http.ResponseWriter, r *http.Request, d *middleware.CtxServerData, msg string, err error, code int) []byte {
	if r.Method == http.MethodHead {
		w.WriteHeader(code)
		return nil
	}

	out, ct := d.ErrorWriter()(msg, err)

	if ct == "" {
		ct = content.TypeText
	}

	content.SetTypeHeader(w, ct)
	content.SetLenHeader(w, len(out))

	w.WriteHeader(code)

	return out
}

func writeErrorContent(w http.ResponseWriter, r *http.Request, d *middleware.CtxServerData, msg string, err error, code int) (int, error) {
	out := getErrorContent(w, r, d, msg, err, code)
	if len(out) > 0 {
		return w.Write(out)
	}

	return 0, nil
}
