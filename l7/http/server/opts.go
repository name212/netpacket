// Copyright 2026
// license that can be found in the LICENSE file.

package server

import (
	htls "crypto/tls"
	"log/slog"
	"net/http"
	"time"

	"github.com/name212/netpacket/l7/http/server/cert"
	"github.com/name212/netpacket/l7/http/server/middleware"
	"github.com/name212/netpacket/utils/value"
)

// PanicHandler is invoked after the server recovers from a panic in an HTTP handler.
type PanicHandler func(err any, trace string)

// DummyPanicHandler is a no-op [PanicHandler] used when panic recovery logging is sufficient.
func DummyPanicHandler(any, string) {}

type (
	// Timeouts configures read, header-read, write, and idle timeouts for [http.Server].
	Timeouts struct {
		read       time.Duration
		readHeader time.Duration
		write      time.Duration
		idle       time.Duration
	}

	// HeadersOpts configures HTTP request header size and count limits.
	HeadersOpts struct {
		disableOptionsHandler bool
		maxHeaderBytes        int
		maxHeaderValueCount   int
	}

	// HTTP2Opts configures HTTP/2 protocol settings for the server.
	HTTP2Opts struct {
		cfg         *http.HTTP2Config
		unencrypted bool
		only        bool
	}

	// ServerOpts holds internal configuration assembled from [ServerOpt] functional options.
	ServerOpts struct {
		errorWriter      middleware.ErrorWriter
		handler          http.Handler
		userIDConsumer   middleware.UserIDConsumer
		requestIDLen     int
		panicHandler     PanicHandler
		parentLogger     *slog.Logger
		healthZ          HealthZHandler
		readyZ           ReadyZHandler
		timeouts         *Timeouts
		headersOpts      *HeadersOpts
		tls              cert.TLSConfigGetter
		http2            *HTTP2Opts
		protocols        *http.Protocols
		noAccessLogs     bool
		healthPathPrefix string
	}

	// ServerOpt mutates [ServerOpts] when configuring a server.
	ServerOpt func(*ServerOpts)
)

func newServerOpts() *ServerOpts {
	p := &http.Protocols{}
	p.SetHTTP1(true)
	p.SetHTTP2(true)
	p.SetUnencryptedHTTP2(false)

	return &ServerOpts{
		errorWriter:      middleware.TextErrorWriter,
		handler:          nil,
		userIDConsumer:   nil,
		requestIDLen:     16,
		panicHandler:     nil,
		parentLogger:     nil,
		timeouts:         NewTimeouts(),
		headersOpts:      NewHeadersOpts(),
		tls:              cert.NewDirectTLSConfigGetter(nil),
		http2:            nil,
		protocols:        p,
		noAccessLogs:     false,
		healthPathPrefix: "",
	}
}

// WithErrorWriter sets the [middleware.ErrorWriter] used to serialize error responses.
func WithErrorWriter(errorWriter middleware.ErrorWriter) ServerOpt {
	return func(so *ServerOpts) {
		if errorWriter != nil {
			so.errorWriter = errorWriter
		}
	}
}

// WithHandler sets the primary [http.Handler] serving non-health routes.
func WithHandler(handler http.Handler) ServerOpt {
	return func(so *ServerOpts) {
		if !value.IsNil(handler) {
			so.handler = handler
		}
	}
}

// WithUserIDConsumer enables user ID extraction middleware using c.
func WithUserIDConsumer(c middleware.UserIDConsumer) ServerOpt {
	return func(so *ServerOpts) {
		so.userIDConsumer = c
	}
}

// WithDefaultUserIDConsumer enables user ID extraction from the X-User-ID header.
func WithDefaultUserIDConsumer() ServerOpt {
	return func(so *ServerOpts) {
		so.userIDConsumer = middleware.ReadUserNameFromHeader
	}
}

// WithRequestIDLen sets the length of generated correlation request IDs (default 16).
func WithRequestIDLen(l int) ServerOpt {
	return func(so *ServerOpts) {
		if l > 0 {
			so.requestIDLen = l
		}
	}
}

// WithPanicHandler enables panic recovery middleware and registers h as the recovery callback.
func WithPanicHandler(h PanicHandler) ServerOpt {
	return func(so *ServerOpts) {
		so.panicHandler = h
	}
}

// WithParentLogger sets the base [*slog.Logger] from which the server logger is derived.
func WithParentLogger(logger *slog.Logger) ServerOpt {
	return func(so *ServerOpts) {
		so.parentLogger = logger
	}
}

// WithHealthZHandler sets a custom liveness check callback for [HealthZPath].
func WithHealthZHandler(h HealthZHandler) ServerOpt {
	return func(so *ServerOpts) {
		so.healthZ = h
	}
}

// WithReadyZHandler registers [ReadyZPath] and sets h as its readiness check callback.
func WithReadyZHandler(h ReadyZHandler) ServerOpt {
	return func(so *ServerOpts) {
		so.readyZ = h
	}
}

// WithHealthReadyZPathPrefix sets an optional URL path prefix prepended to [HealthZPath] and [ReadyZPath].
func WithHealthReadyZPathPrefix(prefix string) ServerOpt {
	return func(so *ServerOpts) {
		so.healthPathPrefix = prefix
	}
}

// WithTimeouts applies custom server [Timeouts].
func WithTimeouts(t *Timeouts) ServerOpt {
	return func(so *ServerOpts) {
		if t != nil {
			so.timeouts = t
		}
	}
}

// WithHeadersOpts applies custom [HeadersOpts] header limits.
func WithHeadersOpts(h *HeadersOpts) ServerOpt {
	return func(so *ServerOpts) {
		if h != nil {
			so.headersOpts = h
		}
	}
}

// WithTLS enables HTTPS using static TLS configuration t.
func WithTLS(t *htls.Config) ServerOpt {
	return func(so *ServerOpts) {
		if t != nil {
			so.tls = cert.NewDirectTLSConfigGetter(t)
		}
	}
}

// WithTLSGetter enables HTTPS using a custom [cert.TLSConfigGetter].
func WithTLSGetter(getter cert.TLSConfigGetter) ServerOpt {
	return func(so *ServerOpts) {
		if getter != nil {
			so.tls = getter
		}
	}
}

// WithTLSKeys enables HTTPS using certPath and keyPath with optional periodic reloadDur.
func WithTLSKeys(certPath string, keyPath string, reloadDur ...time.Duration) (ServerOpt, error) {
	getter, err := cert.NewFileTLSConfigGetter(certPath, keyPath, reloadDur...)
	if err != nil {
		return nil, err
	}

	return func(so *ServerOpts) {
		so.tls = getter
	}, nil
}

// WithDisableHTTP2 restricts the server to HTTP/1.1 only.
func WithDisableHTTP2() ServerOpt {
	return func(so *ServerOpts) {
		so.protocols.SetHTTP1(true)
		so.protocols.SetHTTP2(false)
		so.protocols.SetUnencryptedHTTP2(false)
	}
}

// WithHTTP2 configures HTTP/2 behavior using opts.
func WithHTTP2(opts *HTTP2Opts) ServerOpt {
	return func(so *ServerOpts) {
		if opts == nil {
			return
		}

		so.http2 = opts

		so.protocols.SetHTTP2(true)

		if opts.unencrypted {
			so.protocols.SetUnencryptedHTTP2(true)
		}

		if opts.only {
			so.protocols.SetHTTP1(false)
		}
	}
}

// WithNoAccessLogs suppresses per-request access logs on the server.
func WithNoAccessLogs() ServerOpt {
	return func(so *ServerOpts) {
		so.noAccessLogs = true
	}
}

// DefaultTimeout is the default read, read-header, and write timeout (15s).
var DefaultTimeout = 15 * time.Second

// NewTimeouts returns [Timeouts] initialized with [DefaultTimeout].
func NewTimeouts() *Timeouts {
	return &Timeouts{
		read:       DefaultTimeout,
		readHeader: DefaultTimeout,
		write:      DefaultTimeout,
	}
}

// WithRead sets the maximum duration for reading the entire request body and returns t.
func (t *Timeouts) WithRead(d time.Duration) *Timeouts {
	t.read = d
	return t
}

// WithReadHeader sets the duration allowed to read request headers and returns t.
func (t *Timeouts) WithReadHeader(d time.Duration) *Timeouts {
	t.readHeader = d
	return t
}

// WithWrite sets the maximum duration before timing out writes of the response and returns t.
func (t *Timeouts) WithWrite(d time.Duration) *Timeouts {
	t.write = d
	return t
}

// WithIdle sets the maximum duration to wait for the next keep-alive request and returns t.
func (t *Timeouts) WithIdle(d time.Duration) *Timeouts {
	t.idle = d
	return t
}

// NewHeadersOpts returns [HeadersOpts] with default limits (16 KiB max header bytes, OPTIONS handler disabled).
func NewHeadersOpts() *HeadersOpts {
	return &HeadersOpts{
		disableOptionsHandler: true,
		maxHeaderBytes:        16 * 1024,
		maxHeaderValueCount:   0,
	}
}

// WithDisableOptionsHandler controls whether automatic OPTIONS responses are disabled and returns h.
func (h *HeadersOpts) WithDisableOptionsHandler(d bool) *HeadersOpts {
	h.disableOptionsHandler = d
	return h
}

// WithMaxHeaderBytes sets the maximum permitted request header size in bytes and returns h.
func (h *HeadersOpts) WithMaxHeaderBytes(b int) *HeadersOpts {
	if b >= 0 {
		h.maxHeaderBytes = b
	}
	return h
}

// WithMaxHeaderCount sets the maximum permitted number of header values and returns h.
func (h *HeadersOpts) WithMaxHeaderCount(b int) *HeadersOpts {
	if b >= 0 {
		h.maxHeaderValueCount = b
	}
	return h
}

// InfinityHeaders removes custom header byte and value count limits on h and returns h.
func (h *HeadersOpts) InfinityHeaders() *HeadersOpts {
	return h.WithMaxHeaderBytes(0).WithMaxHeaderCount(0)
}

// NewHTTP2Opts wraps a non-nil [http.HTTP2Config] in [HTTP2Opts] (panics if cfg is nil).
func NewHTTP2Opts(cfg *http.HTTP2Config) *HTTP2Opts {
	if cfg == nil {
		panic("pass nil config to NewHTTP2Opts")
	}

	return &HTTP2Opts{
		cfg:         cfg,
		unencrypted: false,
		only:        true,
	}
}

// EnableUnencrypted enables cleartext HTTP/2 (h2c) on h and returns h.
func (h *HTTP2Opts) EnableUnencrypted() *HTTP2Opts {
	h.unencrypted = true
	return h
}

// OnlyHTTP2 disables HTTP/1.1 fallback on h so only HTTP/2 is served, returning h.
func (h *HTTP2Opts) OnlyHTTP2() *HTTP2Opts {
	h.only = true
	return h
}
