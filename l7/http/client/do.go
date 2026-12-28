// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/name212/netpacket/host"
	"github.com/name212/netpacket/l7/http/content"
	l7url "github.com/name212/netpacket/l7/url"
	"github.com/name212/netpacket/utils/value"
)

func (c *Client) boundLocalIP() (string, string) {
	if c.overIP == nil {
		return "", ""
	}

	return c.overIP.ip, c.overIP.zone
}

func (c *Client) resolveTargetLocalIP(ctx context.Context, requestOpts *RequestOpts) (string, string, string, bool, bool, error) {
	effectiveOverIP := requestOpts.overIP
	if effectiveOverIP == nil {
		effectiveOverIP = c.overIP
	}

	if c.addr.IsUnix() || effectiveOverIP == nil {
		return "", "", "", false, false, nil
	}

	baseIP, baseZone := c.boundLocalIP()

	if effectiveOverIP.ifaceName != "" {
		iface, err := host.FindNetInterfaceByName(ctx, effectiveOverIP.ifaceName)
		if err != nil {
			return "", "", "", false, false, fmt.Errorf("find interface '%s': %w", effectiveOverIP.ifaceName, err)
		}

		if !iface.IsUp() {
			return "", "", "", false, false, fmt.Errorf("interface '%s' is not up (state: %s)", iface.Name, iface.State)
		}

		var chosenIP, chosenZone string

		switch {
		case iface.V4Addr.IsValid():
			chosenIP = iface.V4Addr.Addr().Unmap().String()
		case iface.V6Addr.IsValid():
			v6 := iface.V6Addr.Addr().Unmap()
			chosenIP = v6.String()
			if v6.IsLinkLocalUnicast() {
				chosenZone = iface.Name
			}
		default:
			return "", "", "", false, false, fmt.Errorf("interface '%s' has no valid IPv4 or IPv6 address", iface.Name)
		}

		// if bindHard == true, base transport in NewClient always without Control, so replace anyway
		if chosenIP == baseIP && chosenZone == baseZone && !effectiveOverIP.bindHard {
			return "", "", "", false, false, nil
		}

		// pass iface.Name (for case if find by altname-alias, for SO_BINDTODEVICE needs real name)
		return chosenIP, chosenZone, iface.Name, effectiveOverIP.bindHard, true, nil
	}

	if effectiveOverIP.ip != "" {
		if effectiveOverIP.ip == baseIP && effectiveOverIP.zone == baseZone {
			return "", "", "", false, false, nil
		}

		return effectiveOverIP.ip, effectiveOverIP.zone, "", false, true, nil
	}

	return "", "", "", false, false, nil
}

func (c *Client) prepareClient(ctx context.Context, cl *http.Client, requestOpts *RequestOpts) (*http.Client, error) {
	needInsecure := requestOpts.isHTTPS() && requestOpts.insecure &&
		(c.transport.TLSClientConfig == nil || !c.transport.TLSClientConfig.InsecureSkipVerify)

	targetIP, targetZone, targetIface, bindHard, needLocalIP, err := c.resolveTargetLocalIP(ctx, requestOpts)
	if err != nil {
		return nil, err
	}

	if !needInsecure && !needLocalIP {
		return cl, nil
	}

	clonedClient := c.newClientFn()
	newTransport := c.transport.Clone()
	newTransport.DisableKeepAlives = true

	if needInsecure {
		if newTransport.TLSClientConfig == nil {
			newTransport.TLSClientConfig = &tls.Config{}
		}
		newTransport.TLSClientConfig.InsecureSkipVerify = true
	}

	if needLocalIP {
		newTransport.DialContext = buildDialContext(c.dialProtocol, c.dialHost, targetIP, targetZone, targetIface, bindHard)
	}

	clonedClient.Transport = newTransport

	return clonedClient, nil
}

func (c *Client) prepareRequestOpts(method string, path string, opts []RequestOpt) (*RequestOpts, string, error) {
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

	if err := l7url.IsFullAndValid(rURL); err != nil {
		return nil, "", err
	}

	if requestOpts.retrierFactory != nil {
		requestOpts.retrier = requestOpts.retrierFactory()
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
	if parent == nil { 
		parent = context.Background() 
	}
	
	requestOpts, urlStr, err := c.prepareRequestOpts(method, path, opts)
	if err != nil {
		return nil, err
	}

	defer requestOpts.stopRetrier()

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

	cl, err = c.prepareClient(parent, cl, requestOpts)
	if err != nil {
		return nil, c.err("cannot prepare client", err, method, passedPath)
	}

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
			if parent.Err() == nil && requestOpts.retrier != nil {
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
			if parent.Err() == nil && requestOpts.retrier != nil {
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
