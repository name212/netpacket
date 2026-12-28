// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"io"
	"log/slog"
	"net/netip"
	"time"

	"github.com/name212/netpacket/host/iface"
)

type responseHeadersFilter func(k string) bool

// RequestOpts holds per-request configuration overriding [ClientOpts].
type RequestOpts struct {
	*ClientOpts

	body                  io.ReadCloser
	responseHeadersDest   Headers
	responseHeadersFilter responseHeadersFilter
	retrier               *Retrier
}

// RequestOpt mutates [RequestOpts] for a single HTTP request.
type RequestOpt func(o *RequestOpts)

func newRequestOpts() *RequestOpts {
	res := &RequestOpts{
		ClientOpts:            newClientOpts(),
		body:                  nil,
		responseHeadersDest:   nil,
		responseHeadersFilter: noResponseHeadersFilter,
	}

	return res
}

// WithTimeout overrides the per-attempt timeout for this request.
func WithTimeout(timeout time.Duration) RequestOpt {
	return func(o *RequestOpts) {
		WithClientTimeout(timeout)(o.ClientOpts)
	}
}

// WithStatusChecker overrides the [StatusChecker] predicate for this request.
func WithStatusChecker(c StatusChecker) RequestOpt {
	return func(o *RequestOpts) {
		WithClientStatusChecker(c)(o.ClientOpts)
	}
}

// WithLogger overrides the structured [*slog.Logger] for this request.
func WithLogger(logger *slog.Logger) RequestOpt {
	return func(o *RequestOpts) {
		WithClientLogger(logger)(o.ClientOpts)
	}
}

// WithBodyBytes sets the request payload from byte slice b.
func WithBodyBytes(b []byte) RequestOpt {
	return func(o *RequestOpts) {
		if len(b) == 0 {
			return
		}

		o.body = newReaderCloseBytes(b)
	}
}

// WithBody sets the request payload from string b.
func WithBody(b string) RequestOpt {
	return func(o *RequestOpts) {
		if b == "" {
			return
		}

		WithBodyBytes([]byte(b))(o)
	}
}

// WithBodyReader sets the request payload stream from [io.Reader] b.
func WithBodyReader(b io.Reader) RequestOpt {
	return func(o *RequestOpts) {
		o.body = newReaderClose(b)
	}
}

// WithBodyReadCloser sets the request payload stream from [io.ReadCloser] b.
func WithBodyReadCloser(b io.ReadCloser) RequestOpt {
	return func(o *RequestOpts) {
		o.body = newReaderClose(b)
	}
}

// WithNoAutoCloseResponseBody keeps [ResponseBody] open after [ResponseBody.ReadBytes] or [ResponseBody.Copy].
func WithNoAutoCloseResponseBody() RequestOpt {
	return func(o *RequestOpts) {
		o.autoCloseResponseBody = false
	}
}

// WithAutoCloseResponseBody closes [ResponseBody] automatically after [ResponseBody.ReadBytes] or [ResponseBody.Copy].
func WithAutoCloseResponseBody() RequestOpt {
	return func(o *RequestOpts) {
		o.autoCloseResponseBody = true
	}
}

// WithUserID sets the X-User-ID header for this request.
func WithUserID(id string) RequestOpt {
	return func(o *RequestOpts) {
		WithClientUserID(id)(o.ClientOpts)
	}
}

// WithUserAgent sets the User-Agent header for this request.
func WithUserAgent(a string) RequestOpt {
	return func(o *RequestOpts) {
		WithClientUserAgent(a)(o.ClientOpts)
	}
}

// WithHeaders merges headers h into this request.
func WithHeaders(h Headers) RequestOpt {
	return func(o *RequestOpts) {
		WithClientHeaders(h)(o.ClientOpts)
	}
}

// WithResponseHeaders copies response headers (optionally filtered by headersToConsume) into dest.
func WithResponseHeaders(dest Headers, headersToConsume ...string) RequestOpt {
	return func(o *RequestOpts) {
		if dest == nil {
			return
		}

		o.responseHeadersDest = dest

		if len(headersToConsume) > 0 {
			o.responseHeadersFilter = getResponseHeadersFilter(headersToConsume)
		}
	}
}

// WithLogResponseBodyWhenError sets log level l and max byte limit for logging error response bodies on this request.
func WithLogResponseBodyWhenError(l slog.Level, limit int64) RequestOpt {
	return func(o *RequestOpts) {
		WithClientLogResponseBodyWhenError(l, limit)(o.ClientOpts)
	}
}

// WithNoLogResponseBodyWhenError disables response body logging on error for this request.
func WithNoLogResponseBodyWhenError() RequestOpt {
	return func(o *RequestOpts) {
		WithClientNoLogResponseBodyWhenError()(o.ClientOpts)
	}
}

// WithHTTPS forces the "https" URL scheme for this request.
func WithHTTPS() RequestOpt {
	return func(o *RequestOpts) {
		WithClientHTTPS()(o.ClientOpts)
	}
}

// WithInsecure disables TLS certificate verification for this request.
func WithInsecure() RequestOpt {
	return func(o *RequestOpts) {
		WithClientInsecure()(o.ClientOpts)
	}
}

// WithRetryAttempts configures retry attempts and sleep interval for this request.
func WithRetryAttempts(attempts int, sleep time.Duration, retryStatusCodes ...int) RequestOpt {
	return func(o *RequestOpts) {
		WithClientRetryAttempts(attempts, sleep, retryStatusCodes...)(o.ClientOpts)
	}
}

// WithRetryAttemptsDefaultSleep configures retry attempts with [RetryDefaultSleep] for this request.
func WithRetryAttemptsDefaultSleep(attempts int, retryStatusCodes ...int) RequestOpt {
	return func(o *RequestOpts) {
		WithClientRetryAttemptsDefaultSleep(attempts, retryStatusCodes...)(o.ClientOpts)
	}
}

// WithWithRetrier attaches a custom [Retrier] to this request.
func WithWithRetrier(r *Retrier) RequestOpt {
	return func(o *RequestOpts) {
		WithClientRetrier(r)(o.ClientOpts)
	}
}

// WithOverIPString binds outgoing TCP connections for this request to the local IP address parsed from ip.
func WithOverIPString(ip string) (RequestOpt, error) {
	opt, err := WithClientOverIPString(ip)
	if err != nil {
		return nil, err
	}

	return func(o *RequestOpts) {
		opt(o.ClientOpts)
	}, nil
}

// WithOverIP binds outgoing TCP connections for this request to the local IP address ip.
func WithOverIP(ip netip.Addr) (RequestOpt, error) {
	opt, err := WithClientOverIP(ip)
	if err != nil {
		return nil, err
	}

	return func(o *RequestOpts) {
		opt(o.ClientOpts)
	}, nil
}

// WithOverInterfaceName resolves the local IP from network interface ifaceName for this request.
// If bindHard is true on linux use SO_BINDTODEVICE (needs root or CAP_NET_RAW capability)
func WithOverInterfaceName(ifaceName string, bindHard ...bool) RequestOpt {
	opt := WithClientOverInterfaceName(ifaceName, bindHard...)
	return func(o *RequestOpts) {
		opt(o.ClientOpts)
	}
}

// WithOverInterface resolves the local IP from iface's name for this request.
// If bindHard is true on linux use SO_BINDTODEVICE (needs root or CAP_NET_RAW capability)
func WithOverInterface(iface *iface.NetInterface, bindHard ...bool) RequestOpt {
	opt := WithClientOverInterface(iface, bindHard...)
	return func(o *RequestOpts) {
		opt(o.ClientOpts)
	}
}

func noResponseHeadersFilter(string) bool {
	return true
}

func getResponseHeadersFilter(headers []string) responseHeadersFilter {
	fm := make(map[string]struct{}, len(headers))
	for _, h := range headers {
		fm[h] = struct{}{}
	}

	return func(k string) bool {
		_, ok := fm[k]
		return ok
	}
}

func clientsOptsToRequest(opts []ClientOpt) []RequestOpt {
	if len(opts) == 0 {
		return nil
	}

	res := make([]RequestOpt, 0, len(opts))

	for _, opt := range opts {
		f := func(o *RequestOpts) {
			opt(o.ClientOpts)
		}

		res = append(res, f)
	}

	return res
}

func (o *RequestOpts) stopRetrier() {
	if o != nil && o.retrier != nil {
		o.retrier.stopTimer()
	}
}
