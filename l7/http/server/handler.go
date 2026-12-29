// Copyright 2026
// license that can be found in the LICENSE file.

package server

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/name212/netpacket/l7/http/server/log"
	"github.com/name212/netpacket/l7/http/server/middleware"
	"github.com/name212/netpacket/l7/http/server/response"
	l7url "github.com/name212/netpacket/l7/url"
	"github.com/name212/netpacket/utils/value"
)

// Built-in health and readiness endpoint paths and response payload.
const (
	HealthZPath = "/_healthz"
	ReadyZPath  = "/_readyz"

	OKHealthZResponse = "OK"
)

var (
	okHealthZResponse = []byte(OKHealthZResponse)
)

type (
	healthHandler func(*http.Request) error
	// HealthZHandler validates liveness for requests to [HealthZPath].
	HealthZHandler = healthHandler
	// ReadyZHandler validates readiness for requests to [ReadyZPath].
	ReadyZHandler = healthHandler
)

func getHandler(opts *middleWareParams, bindAddr string) http.Handler {
	healthHandler := newHealthCheckHandler(opts.ServerOpts)

	panicHandler := opts.panicHandler

	handlePanic := func(w http.ResponseWriter, r *http.Request, errAny any, trace []byte) {
		err := fmt.Errorf("panic: %v", errAny)

		t := string(trace)

		if opts.logger != nil {
			opts.logger.RequestPanic(r, err, t)
		} else {
			log.PanicDefault(err, t, bindAddr)
		}

		response.Panic(w, r, err)

		panicHandler(errAny, t)
	}

	userHandler := opts.handler

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rootRequest := r
		defer func() {
			BodyClose(rootRequest)
		}()

		if panicHandler != nil {
			defer func() {
				err := recover()
				if value.IsNil(err) {
					return
				}
				handlePanic(w, r, err, debug.Stack())
			}()
		}

		if healthHandlerFunc, shouldHandle := healthHandler.getHealthHandler(r); shouldHandle {
			if r = setMiddlewaresHealth(w, r, opts); r != nil {
				healthHandler.doHealth(w, r, healthHandlerFunc)
			}

			return
		}

		if r = setMiddlewares(w, r, opts); r == nil {
			return
		}

		if value.IsNil(userHandler) {
			response.NotFound(w, r)
			return
		}

		userHandler.ServeHTTP(w, r)
	})
}

func setMiddlewares(w http.ResponseWriter, r *http.Request, opts *middleWareParams) *http.Request {
	if opts.userIDConsumer != nil {
		return middleware.SetAllGeneralCtxAllParamsOnly(w, r, opts)
	}

	return middleware.SetGeneralCtxParamsOnly(r, opts)
}

func setMiddlewaresHealth(_ http.ResponseWriter, r *http.Request, opts *middleWareParams) *http.Request {
	return middleware.SetGeneralCtxParamsOnly(r, opts)
}

type healthCheckHandler struct {
	readyZ         ReadyZHandler
	readyZFullPath string

	healthZ         HealthZHandler
	healthZFullPath string
}

func newHealthCheckHandler(opts *ServerOpts) *healthCheckHandler {
	return &healthCheckHandler{
		healthZ:         opts.healthZ,
		healthZFullPath: l7url.PrependPathPrefix(HealthZPath, opts.healthPathPrefix),

		readyZ:         opts.readyZ,
		readyZFullPath: l7url.PrependPathPrefix(ReadyZPath, opts.healthPathPrefix),
	}
}

func (h *healthCheckHandler) getHealthHandler(r *http.Request) (healthHandler, bool) {
	switch r.URL.Path {
	case h.healthZFullPath:
		return h.healthZ, true
	case h.readyZFullPath:
		if h.readyZ == nil {
			return nil, false
		}

		return h.readyZ, true
	}

	return nil, false
}

func (h *healthCheckHandler) doHealth(w http.ResponseWriter, r *http.Request, handler healthHandler) {
	if !IsHead(r) && !IsGet(r) {
		response.Error(
			w,
			r,
			http.StatusBadRequest,
			fmt.Sprintf("incorrect method '%s' for healthz, should be '%s' or '%s'", r.Method, http.MethodHead, http.MethodGet),
			nil,
		)
		return
	}

	if handler != nil {
		if err := handler(r); err != nil {
			response.InternalError(
				w,
				r,
				"not health",
				err,
			)

			return
		}
	}

	if IsGet(r) {
		response.OK(w, r, okHealthZResponse)
		return
	}

	response.Head(w, r, http.StatusOK)
}

type middleWareParams struct {
	*ServerOpts
	logger *log.Logger
}

func newMiddleWareParams(opts *ServerOpts, logger *log.Logger) *middleWareParams {
	return &middleWareParams{
		ServerOpts: opts,
		logger:     logger,
	}
}

func (p *middleWareParams) ErrorWriter() middleware.ErrorWriter {
	return p.errorWriter
}

func (p *middleWareParams) Logger() *log.Logger {
	return p.logger
}

func (p *middleWareParams) UserIDConsumer() middleware.UserIDConsumer {
	return p.userIDConsumer
}

func (p *middleWareParams) RequestIDLen() int {
	return p.requestIDLen
}
