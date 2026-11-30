// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/name212/netpacket/l7/http/client/pool"
	"github.com/name212/netpacket/l7/http/content"
	"github.com/name212/netpacket/utils/value"
)

var (
	ErrTimeout           = fmt.Errorf("timeout")
	ErrInvalidStatusCode = fmt.Errorf("invalid status code")
)

type (
	URLPreparator func(*url.URL) *url.URL
	StatusChecker func(code int) bool
)

type Addr interface {
	Addr() string

	IsUnix() bool
	ExtractUnixSocketPath() (string, error)
}

type Client struct {
	transport   *http.Transport
	clientsPool *pool.Pool[*http.Client]
	newClientFn func() *http.Client

	hostURLPreparator URLPreparator
	urlPreparator     URLPreparator

	logger *slog.Logger

	isUnix bool
	host   string

	requestOpts []RequestOpt
}

func NewClient(addr Addr, opts ...ClientOpt) (*Client, error) {
	if value.IsNil(addr) {
		return nil, fmt.Errorf("pass nil Addr to http client")
	}

	passedHost := addr.Addr()

	if passedHost == "" {
		return nil, fmt.Errorf("pass empty host to http client")
	}

	dialHost := passedHost

	clientOpts := newClientOpts()
	for _, o := range opts {
		o(clientOpts)
	}

	logger := clientOpts.logger
	if logger != nil {
		logger = slog.New(logger.Handler())
	}

	hostForURL := addr.Addr()
	dialProtocol := "tcp"
	isUnix := false

	if addr.IsUnix() {
		unixPath, err := addr.ExtractUnixSocketPath()
		if err != nil {
			return nil, err
		}

		dialProtocol = "unix"
		dialHost = unixPath
		hostForURL = "127.0.0.1"
		isUnix = true
	} else {
		host, port, err := net.SplitHostPort(dialHost)
		if err != nil {
			return nil, fmt.Errorf("cannot extract host from '%s': %w", dialHost, err)
		}

		switch host {
		case "0.0.0.0":
			hst := net.JoinHostPort("127.0.0.1", port)
			dialHost = hst
			hostForURL = hst
			passedHost = hst
		case "::":
			hst := net.JoinHostPort("::", port)
			dialHost = hst
			hostForURL = hst
			passedHost = hst
		}
	}

	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, fmt.Errorf("http.DefaultTransport is not *http.Transport")
	}

	resultTransport := defaultTransport.Clone()
	defaultDialContext := defaultTransport.DialContext

	resultTransport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
		return defaultDialContext(ctx, dialProtocol, dialHost)
	}

	resultTransport.Proxy = http.ProxyFromEnvironment

	if clientOpts.isHTTPS() && clientOpts.insecure {
		resultTransport.TLSClientConfig.InsecureSkipVerify = true
	}

	hostURLPreparator := DummyURLPreparator
	if !clientOpts.noReplaceHost {
		hostURLPreparator = func(u *url.URL) *url.URL {
			u.Host = hostForURL
			return u
		}
	}

	c := &Client{
		transport:         resultTransport,
		hostURLPreparator: hostURLPreparator,
		urlPreparator:     clientOpts.urlPreparator,
		logger:            logger,
		isUnix:            isUnix,
		host:              passedHost,
		requestOpts:       clientsOptsToRequest(opts),
	}

	c.newClientFn = func() *http.Client {
		return &http.Client{
			Transport: resultTransport,
		}
	}

	c.clientsPool = pool.NewPool(c.newClientFn)

	return c, nil
}

func NewClientForURL(u *url.URL, opts ...ClientOpt) (*Client, error) {
	addr, err := NewURLAddr(u)
	if err != nil {
		return nil, fmt.Errorf("cannot create client for url: %w", err)
	}

	passOpts := opts

	if u.Scheme == schemeHTTPS {
		passOpts = append(passOpts, WithClientHTTPS())
	}

	return NewClient(addr, passOpts...)
}

func (c *Client) Get(parent context.Context, path string, opts ...RequestOpt) (*ResponseBody, error) {
	return c.do(parent, http.MethodGet, path, opts)
}

func Get(parent context.Context, addr Addr, path string, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClient(addr)
	if err != nil {
		return nil, err
	}

	return c.Get(parent, path, opts...)
}

func GetURL(parent context.Context, u *url.URL, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClientForURL(u)
	if err != nil {
		return nil, err
	}

	return c.Get(parent, GetFullPathFromURL(u), opts...)
}

func (c *Client) Post(parent context.Context, path string, opts ...RequestOpt) (*ResponseBody, error) {
	return c.do(parent, http.MethodPost, path, opts)
}

func Post(parent context.Context, addr Addr, path string, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClient(addr)
	if err != nil {
		return nil, err
	}

	return c.Post(parent, path, opts...)
}

func PostURL(parent context.Context, u *url.URL, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClientForURL(u)
	if err != nil {
		return nil, err
	}

	return c.Post(parent, GetFullPathFromURL(u), opts...)
}

func (c *Client) Head(parent context.Context, path string, opts ...RequestOpt) error {
	r, err := c.do(parent, http.MethodHead, path, opts)

	err = appendErr(err, r.Close())

	return err
}

func Head(parent context.Context, addr Addr, path string, opts ...RequestOpt) error {
	c, err := NewClient(addr)
	if err != nil {
		return err
	}

	return c.Head(parent, path, opts...)
}

func HeadURL(parent context.Context, u *url.URL, opts ...RequestOpt) error {
	c, err := NewClientForURL(u)
	if err != nil {
		return err
	}

	return c.Head(parent, GetFullPathFromURL(u), opts...)
}

func (c *Client) Delete(parent context.Context, path string, opts ...RequestOpt) (*ResponseBody, error) {
	return c.do(parent, http.MethodDelete, path, opts)
}

func Delete(parent context.Context, addr Addr, path string, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClient(addr)
	if err != nil {
		return nil, err
	}

	return c.Delete(parent, path, opts...)
}

func DeleteURL(parent context.Context, u *url.URL, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClientForURL(u)
	if err != nil {
		return nil, err
	}

	return c.Delete(parent, GetFullPathFromURL(u), opts...)
}

func (c *Client) Put(parent context.Context, path string, opts ...RequestOpt) (*ResponseBody, error) {
	return c.do(parent, http.MethodPut, path, opts)
}

func Put(parent context.Context, addr Addr, path string, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClient(addr)
	if err != nil {
		return nil, err
	}

	return c.Put(parent, path, opts...)
}

func PutURL(parent context.Context, u *url.URL, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClientForURL(u)
	if err != nil {
		return nil, err
	}

	return c.Put(parent, GetFullPathFromURL(u), opts...)
}

func (c *Client) Patch(parent context.Context, path string, opts ...RequestOpt) (*ResponseBody, error) {
	return c.do(parent, http.MethodPatch, path, opts)
}

func Patch(parent context.Context, addr Addr, path string, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClient(addr)
	if err != nil {
		return nil, err
	}

	return c.Patch(parent, path, opts...)
}

func PatchURL(parent context.Context, u *url.URL, opts ...RequestOpt) (*ResponseBody, error) {
	c, err := NewClientForURL(u)
	if err != nil {
		return nil, err
	}

	return c.Patch(parent, GetFullPathFromURL(u), opts...)
}

func (c *Client) prepareClient(cl *http.Client, requestOpts *RequestOpts) *http.Client {
	if !requestOpts.isHTTPS() || !requestOpts.insecure {
		return cl
	}

	if c.transport.TLSClientConfig.InsecureSkipVerify {
		return cl
	}

	cl = c.newClientFn()
	newTransport := c.transport.Clone()
	newTransport.TLSClientConfig.InsecureSkipVerify = true
	cl.Transport = newTransport

	return cl
}

func (c *Client) prepareRequestOpts(method string, path string, opts []RequestOpt) (*RequestOpts, string, error) {
	if path == "" {
		path = ""
	}

	requestOpts := newRequestOpts()

	for _, o := range c.requestOpts {
		o(requestOpts)
	}

	for _, o := range opts {
		o(requestOpts)
	}

	rURL, err := url.Parse(path)
	if err != nil {
		return nil, "", fmt.Errorf("cannot parse path as url")
	}
	rURL.Scheme = requestOpts.scheme
	rURL = c.hostURLPreparator(rURL)
	rURL = c.urlPreparator(rURL)

	urlStr := rURL.String()

	if _, err := url.Parse(urlStr); err != nil {
		return nil, "", c.err("url is incorrect", err, method, rURL.Path)
	}

	if err := IsFullAndValid(rURL); err != nil {
		return nil, "", err
	}

	return requestOpts, urlStr, nil
}

func (c *Client) getRequest(method, rURL string, requestOpts *RequestOpts) (*http.Request, error) {
	res, err := http.NewRequest(method, rURL, requestOpts.body)
	if err != nil {
		return nil, err
	}

	if len(requestOpts.headers) > 0 {
		for k, v := range requestOpts.headers {
			res.Header.Add(k, v)
		}
	}

	return res, nil
}

func (c *Client) do(parent context.Context, method, path string, opts []RequestOpt) (*ResponseBody, error) {
	requestOpts, urlStr, err := c.prepareRequestOpts(method, path, opts)
	if err != nil {
		return nil, err
	}

	passedPath := path
	if passedPath == "" {
		passedPath = "/"
	}

	cl := c.clientsPool.Get()
	restoreCl := cl
	if cl == nil {
		return nil, c.err("cannot get client", fmt.Errorf("pool return nil"), method, path)
	}

	defer func() {
		c.clientsPool.Put(restoreCl)
	}()

	cl = c.prepareClient(cl, requestOpts)

	var respBody *ResponseBody

	c.setRetrierLogger(requestOpts, method, passedPath)

	for {
		r, err := c.getRequest(method, urlStr, requestOpts)
		if err != nil {
			return nil, c.err("cannot create http request", err, method, passedPath)
		}

		response, cancel, err := c.runRequest(parent, cl, r, requestOpts)

		if err != nil {
			cancel()

			var retryErr error
			if requestOpts.retrier != nil {
				retryErr = requestOpts.retrier.makeRetry(parent, err, 0)
				if retryErr == nil {
					continue
				}
			}

			if urlErr, ok := err.(*url.Error); ok && urlErr.Timeout() {
				return nil, c.errRequest(requestOpts, LogFailRequestMsg, appendErr(ErrTimeout, retryErr), r, 0)
			}

			return nil, c.errRequest(requestOpts, LogFailRequestMsg, appendErr(err, retryErr), r, 0)
		}

		statusCode := response.StatusCode

		if !value.IsNil(response.Body) {
			respBody = newResponseBody(
				response.Body,
				cancel,
				requestOpts.autoCloseResponseBody,
				content.ResponseContentType(response),
			).withMethod(method).withURL(r.URL.Host)
		}

		var retryErr error

		validStatus := requestOpts.statusChecker(statusCode)
		if !validStatus {
			if requestOpts.retrier != nil {
				retryErr = requestOpts.retrier.makeRetry(parent, err, statusCode)
				if retryErr == nil {
					_ = c.handleResponseErr(requestOpts, respBody, r)
					continue
				}
			}

			respBody.withLogger(c.readBodyLogger(requestOpts, r, statusCode))
		} else {
			respBody.withLogger(c.readBodyLogger(requestOpts, r, statusCode))
		}

		c.writeResponseHeaders(response, requestOpts)

		if !validStatus {
			msg := fmt.Sprintf("%v: %d", ErrInvalidStatusCode, statusCode)

			err := ErrInvalidStatusCode

			if retryErr != nil && retryErr == ErrInvalidStatusCode {
				err = nil
			}

			err = appendErr(err, retryErr)

			err = appendErr(err, c.handleResponseErr(requestOpts, respBody, r))

			return respBody, c.errRequest(requestOpts, msg, err, r, statusCode)
		}

		c.log(requestOpts, LogOKRequestMsg, LogFuncInfo, r, statusCode)
		break
	}

	return respBody, nil
}

func (c *Client) writeResponseHeaders(r *http.Response, opts *RequestOpts) {
	if opts.responseHeadersDest == nil {
		return
	}

	if len(r.Header) == 0 {
		return
	}

	for k := range r.Header {
		if !opts.responseHeadersFilter(k) {
			continue
		}

		opts.responseHeadersDest[k] = r.Header.Get(k)
	}
}

func (c *Client) handleResponseErr(requestOpts *RequestOpts, respBody *ResponseBody, r *http.Request) error {
	if respBody == nil {
		return nil
	}

	c.logBody(requestOpts, respBody, r)

	if requestOpts.autoCloseResponseBody {
		if err := respBody.Close(); err != nil {
			c.log(requestOpts, "cannot close response body", LogFuncErr, r, 0)
			return err
		}
	}

	return nil
}

func (c *Client) err(msg string, errR error, method, passedPath string) error {
	return fmt.Errorf(
		"%s '%s %s' to server '%s': %w",
		msg,
		method,
		dropPathParams(passedPath),
		c.host,
		errR,
	)
}

func (c *Client) errRequest(requestOpts *RequestOpts, msg string, errR error, r *http.Request, code int) error {
	res := c.err(msg, errR, r.Method, r.URL.Path)
	if code > 0 {
		res = fmt.Errorf("%w response code %d", res, code)
	}

	c.log(requestOpts, msg, LogFuncErr, r, code, slog.String(LogErrAttr, errR.Error()))

	return res
}

func (c *Client) runRequest(parent context.Context, cl *http.Client, r *http.Request, requestOpts *RequestOpts) (*http.Response, context.CancelFunc, error) {
	c.log(requestOpts, "start request", LogFuncInfo, r, 0)
	c.log(requestOpts, "start request, full url", LogFuncDebug, r, 0, slog.String("full_url", r.URL.String()))

	ctx, cancel := context.WithTimeout(parent, requestOpts.timeout)

	r = r.WithContext(ctx)

	resp, err := cl.Do(r)

	return resp, cancel, err
}

func appendErr(err, err2 error) error {
	if err2 == nil {
		return err
	}

	if err == nil {
		return nil
	}

	return fmt.Errorf("%w; %w", err, err2)
}

func dropPathParams(p string) string {
	return strings.Split(p, "?")[0]
}
