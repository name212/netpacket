// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/name212/netpacket/l7/http/client/pool"
	l7url "github.com/name212/netpacket/l7/url"
	"github.com/name212/netpacket/utils/value"
)

// Sentinel errors returned by [Client] requests.
var (
	// ErrTimeout indicates that an HTTP request exceeded its configured timeout.
	ErrTimeout = fmt.Errorf("timeout")
	// ErrInvalidStatusCode indicates that the server responded with an HTTP status rejected by [StatusChecker].
	ErrInvalidStatusCode = fmt.Errorf("invalid status code")
)

type (
	// URLPreparator transforms a request [*url.URL] before sending.
	URLPreparator func(*url.URL) *url.URL
	// StatusChecker reports whether an HTTP response status code is considered successful.
	StatusChecker func(code int) bool
)

// Addr describes a target TCP or UNIX domain socket server endpoint for [Client].
type Addr interface {
	// Addr returns the "host:port" or "unix:/path" target address.
	Addr() string
	// IsUnix reports whether the target endpoint is a UNIX domain socket.
	IsUnix() bool
	// ExtractUnixSocketPath returns the filesystem path of the UNIX socket.
	ExtractUnixSocketPath() (string, error)
}

// Client sends HTTP and HTTPS requests to a configured [Addr] using a pooled [*http.Client].
// Client is safe for concurrent use by multiple goroutines.
type Client struct {
	addr         Addr
	transport    *http.Transport
	clientsPool  *pool.Pool[*http.Client]
	newClientFn  func() *http.Client
	dialProtocol string
	dialHost     string

	hostURLPreparator URLPreparator
	urlPreparator     URLPreparator

	logger *slog.Logger

	isUnix bool
	host   string
	overIP *overIPOpt

	requestOpts []RequestOpt
}

// NewClient creates a [Client] targeting addr (TCP or UNIX socket) configured with opts.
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
	localIP := ""
	localZone := ""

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
		hostName, port, err := net.SplitHostPort(dialHost)
		if err != nil {
			return nil, fmt.Errorf("cannot extract host from '%s': %w", dialHost, err)
		}

		switch hostName {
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

		if clientOpts.overIP != nil && clientOpts.overIP.ip != "" {
			localIP = clientOpts.overIP.ip
			localZone = clientOpts.overIP.zone
		}
	}

	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, fmt.Errorf("http.DefaultTransport is not *http.Transport")
	}

	resultTransport := defaultTransport.Clone()
	resultTransport.DialContext = buildDialContext(
		dialProtocol,
		dialHost,
		localIP,
		localZone,
		clientOpts.overIP.getIfaceName(),
		clientOpts.overIP.isBindHard(),
	)
	resultTransport.Proxy = http.ProxyFromEnvironment

	if clientOpts.isHTTPS() && clientOpts.insecure {
		if resultTransport.TLSClientConfig == nil {
			resultTransport.TLSClientConfig = &tls.Config{}
		}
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
		addr:              addr,
		transport:         resultTransport,
		dialProtocol:      dialProtocol,
		dialHost:          dialHost,
		hostURLPreparator: hostURLPreparator,
		urlPreparator:     clientOpts.urlPreparator,
		logger:            logger,
		isUnix:            isUnix,
		host:              passedHost,
		overIP:            clientOpts.overIP,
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

// NewClientForURL creates a [Client] targeting u's host and port, enabling HTTPS automatically when u.Scheme is "https".
func NewClientForURL(u *url.URL, opts ...ClientOpt) (*Client, error) {
	addr, err := NewURLAddr(u)
	if err != nil {
		return nil, fmt.Errorf("cannot create client for url: %w", err)
	}

	passOpts := opts

	if u.Scheme == l7url.SchemeHTTPS {
		passOpts = append(passOpts, WithClientHTTPS())
	}

	return NewClient(addr, passOpts...)
}

func buildDialContext(dialProtocol, dialHost, localIP, localZone, ifaceName string, bindHard bool) func(ctx context.Context, _, _ string) (net.Conn, error) {
	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	if dialProtocol != "unix" {
		if localIP != "" {
			if parsed := net.ParseIP(localIP); parsed != nil {
				dialer.LocalAddr = &net.TCPAddr{
					IP:   parsed,
					Port: 0,
					Zone: localZone,
				}
			}
		}

		if bindHard && ifaceName != "" {
			dialer.Control = bindToDeviceControl(ifaceName)
		}
	}

	return func(ctx context.Context, _, _ string) (net.Conn, error) {
		return dialer.DialContext(ctx, dialProtocol, dialHost)
	}
}
