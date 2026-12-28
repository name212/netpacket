// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"fmt"
	"log/slog"
	"math"
	"net/netip"
	"time"

	"github.com/name212/netpacket/host/iface"
	"github.com/name212/netpacket/l7/http/server/middleware"
	l7url "github.com/name212/netpacket/l7/url"
)

// Default client timeout and response body logging size constants.
const (
	DefaultTimeoutSeconds = 10
	DefaultLogBodyLimit   = int64(2 * 1024)

	userAgentHeader = "User-Agent"
	noLogBodyLevel  = math.MaxInt
)

// Headers is a map of HTTP header names to values attached to outgoing requests.
type Headers = map[string]string

// ClientOpts stores default request configuration applied to all requests made by a [Client].
type ClientOpts struct {
	headers               Headers
	timeout               time.Duration
	scheme                string
	logger                *slog.Logger
	noReplaceHost         bool
	urlPreparator         URLPreparator
	statusChecker         StatusChecker
	autoCloseResponseBody bool
	logBodyErr            slog.Level
	logBodyLimit          int64
	retrierFactory        func() *Retrier
	insecure              bool
	overIP                *overIPOpt
}

// ClientOpt mutates [ClientOpts] when constructing a [Client].
type ClientOpt func(o *ClientOpts)

func newClientOpts() *ClientOpts {
	return &ClientOpts{
		headers:               nil,
		timeout:               DefaultTimeoutSeconds * time.Second,
		scheme:                l7url.SchemeHTTP,
		noReplaceHost:         false,
		urlPreparator:         DummyURLPreparator,
		statusChecker:         StatusChecker200X,
		autoCloseResponseBody: true,
		logBodyErr:            slog.LevelDebug,
		logBodyLimit:          DefaultLogBodyLimit,
		retrierFactory:        nil,
		insecure:              false,
		overIP:                nil,
	}
}

// WithClientTimeout sets the default per-attempt request timeout on the client.
func WithClientTimeout(timeout time.Duration) ClientOpt {
	return func(o *ClientOpts) {
		if timeout > 0 {
			o.timeout = timeout
		}
	}
}

// WithClientLogger attaches a structured [*slog.Logger] to the client.
func WithClientLogger(logger *slog.Logger) ClientOpt {
	return func(o *ClientOpts) {
		if logger != nil {
			o.logger = logger
		}
	}
}

// WithClientNoReplaceHost preserves the Host header/URL host instead of overwriting it with the dial address.
func WithClientNoReplaceHost() ClientOpt {
	return func(o *ClientOpts) {
		o.noReplaceHost = true
	}
}

// WithClientStatusChecker sets the default [StatusChecker] predicate used to validate HTTP response codes.
func WithClientStatusChecker(c StatusChecker) ClientOpt {
	return func(o *ClientOpts) {
		if c != nil {
			o.statusChecker = c
		}
	}
}

// WithClientURLPreparator sets a callback to mutate request URLs before dispatch.
func WithClientURLPreparator(p URLPreparator) ClientOpt {
	return func(o *ClientOpts) {
		if p != nil {
			o.urlPreparator = p
		}
	}
}

// WithClientUserID sets a default X-User-ID header on all requests sent by the client.
func WithClientUserID(id string) ClientOpt {
	return func(o *ClientOpts) {
		if id != "" {
			o.addHeader(middleware.UserIDHeader, id)
		}
	}
}

// WithClientUserAgent sets a default User-Agent header on all requests sent by the client.
func WithClientUserAgent(a string) ClientOpt {
	return func(o *ClientOpts) {
		if a != "" {
			o.addHeader(userAgentHeader, a)
		}
	}
}

// WithClientHTTPS configures the client to use the "https" URL scheme by default.
func WithClientHTTPS() ClientOpt {
	return func(o *ClientOpts) {
		o.scheme = l7url.SchemeHTTPS
	}
}

// WithClientInsecure disables TLS certificate verification for HTTPS requests.
func WithClientInsecure() ClientOpt {
	return func(o *ClientOpts) {
		o.insecure = true
	}
}

// WithClientHeaders merges default HTTP headers h into the client configuration.
func WithClientHeaders(h Headers) ClientOpt {
	return func(o *ClientOpts) {
		o.addHeaders(h)
	}
}

// WithClientNoAutoCloseResponseBody disables automatic closing of [ResponseBody] after helper reads.
func WithClientNoAutoCloseResponseBody() ClientOpt {
	return func(o *ClientOpts) {
		o.autoCloseResponseBody = false
	}
}

// WithClientLogResponseBodyWhenError configures log level l and byte limit for logging error response bodies.
func WithClientLogResponseBodyWhenError(l slog.Level, limit int64) ClientOpt {
	return func(o *ClientOpts) {
		o.logBodyErr = l
		if limit > 0 {
			o.logBodyLimit = limit
		}
	}
}

// WithClientNoLogResponseBodyWhenError disables logging response bodies on failed requests.
func WithClientNoLogResponseBodyWhenError() ClientOpt {
	return func(o *ClientOpts) {
		o.logBodyErr = noLogBodyLevel
	}
}

// WithClientRetryAttempts enables automatic retries up to attempts times with fixed sleep delay.
func WithClientRetryAttempts(attempts int, sleep time.Duration, retryStatusCodes ...int) ClientOpt {
	f := newAttemptsRetryFunc(attempts, sleep, LogFuncErr, retryStatusCodes...)
	return func(o *ClientOpts) {
		if f == nil {
			o.retrierFactory = nil
			return
		}
		o.retrierFactory = func() *Retrier {
			return NewRetrier(f)
		}
	}
}

// WithClientRetryAttemptsDefaultSleep enables automatic retries using [RetryDefaultSleep] between attempts.
func WithClientRetryAttemptsDefaultSleep(attempts int, retryStatusCodes ...int) ClientOpt {
	return WithClientRetryAttempts(attempts, RetryDefaultSleep, retryStatusCodes...)
}

// WithClientRetrier attaches a custom [Retrier] to the client.
func WithClientRetrier(r *Retrier) ClientOpt {
	return func(o *ClientOpts) {
		if r == nil {
			o.retrierFactory = nil
			return
		}
		o.retrierFactory = r.clone
	}
}

// WithClientOverIPString binds outgoing TCP connections to the local IP address parsed from ip.
// If ip is empty, it is a no-op; if ip is invalid, it returns an error.
func WithClientOverIPString(ip string) (ClientOpt, error) {
	if ip == "" {
		return func(*ClientOpts) {}, nil
	}

	parsed, err := netip.ParseAddr(ip)
	if err != nil {
		return nil, fmt.Errorf("invalid over ip '%s': %w", ip, err)
	}

	return func(o *ClientOpts) {
		o.overIP = newOverIPOptsFromAddr(parsed)
	}, nil
}

// WithClientOverIP binds outgoing TCP connections to the local IP address ip.
// It returns an error if ip is invalid.
func WithClientOverIP(ip netip.Addr) (ClientOpt, error) {
	if !ip.IsValid() {
		return nil, fmt.Errorf("invalid over ip address")
	}

	overIP := newOverIPOptsFromAddr(ip)

	return func(o *ClientOpts) {
		o.overIP = overIP
	}, nil
}

// WithClientOverInterfaceName resolves the local IP from network interface ifaceName before each request.
// If ifaceName is empty, it is a no-op.
// If bindHard is true on linux use SO_BINDTODEVICE (needs root or CAP_NET_RAW capability)
func WithClientOverInterfaceName(ifaceName string, bindHard ...bool) ClientOpt {
	return func(o *ClientOpts) {
		if ifaceName == "" {
			return
		}

		o.overIP = newOverIPOptsFromName(ifaceName, bindHard)
	}
}

// WithClientOverInterface resolves the local IP from iface's name before each request.
// If bindHard is true on linux use SO_BINDTODEVICE (needs root or CAP_NET_RAW capability)
func WithClientOverInterface(iface *iface.NetInterface, bindHard ...bool) ClientOpt {
	return func(o *ClientOpts) {
		if iface == nil || iface.Name == "" {
			return
		}

		o.overIP = newOverIPOptsFromName(iface.Name, bindHard)
	}
}

// StatusChecker200X reports whether code is in the 2xx range (200 <= code < 299).
func StatusChecker200X(code int) bool {
	return code >= 200 && code < 299
}

func (o *ClientOpts) prepareHeaders() {
	if o.headers == nil {
		o.headers = make(Headers)
	}
}

func (o *ClientOpts) addHeader(k, v string) {
	o.prepareHeaders()
	o.headers[k] = v
}

func (o *ClientOpts) addHeaders(h Headers) {
	if len(h) == 0 {
		return
	}

	o.prepareHeaders()
	for k, v := range h {
		o.headers[k] = v
	}
}

func (o *ClientOpts) getHeader(name string) string {
	res := ""

	if len(o.headers) > 0 {
		if h, ok := o.headers[name]; ok {
			res = h
		}
	}

	return res
}

func (o *ClientOpts) getUserID() string {
	return o.getHeader(middleware.UserIDHeader)
}

func (o *ClientOpts) getUserAgent() string {
	return o.getHeader(userAgentHeader)
}

func (o *ClientOpts) responseBodyErrLogFunc(logger *slog.Logger) LogFunc {
	if logger == nil || o.logBodyErr == noLogBodyLevel {
		return nil
	}

	switch o.logBodyErr {
	case slog.LevelInfo:
		return logger.Info
	case slog.LevelError:
		return logger.Error
	case slog.LevelWarn:
		return logger.Warn
	}

	return logger.Debug
}

func (o *ClientOpts) isHTTPS() bool {
	return o.scheme == l7url.SchemeHTTPS
}

type overIPOpt struct {
	ip        string
	ifaceName string
	zone      string
	bindHard  bool
}

func newOverIPOptsFromName(name string, bindHard []bool) *overIPOpt {
	hard := false

	if len(bindHard) > 0 {
		hard = bindHard[0]
	}

	return &overIPOpt{
		ip:        "",
		ifaceName: name,
		bindHard:  hard,
	}
}

func newOverIPOptsFromAddr(ip netip.Addr) *overIPOpt {
	unmapped := ip.Unmap()
	ipStr := unmapped.String()
	zone := unmapped.Zone()

	return &overIPOpt{
		ip:        ipStr,
		ifaceName: "",
		zone:      zone,
		bindHard:  false,
	}
}

func (o *overIPOpt) isBindHard() bool {
	if o == nil {
		return false
	}

	return o.bindHard
}

func (o *overIPOpt) getIfaceName() string {
	if o == nil {
		return ""
	}

	return o.ifaceName
}
