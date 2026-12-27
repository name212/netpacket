// Copyright 2026
// license that can be found in the LICENSE file.

package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/name212/netpacket/l7/http/server/log"
	"github.com/name212/netpacket/l7/http/server/middleware"
	"github.com/name212/netpacket/utils/value"
)

// BindAddr describes a TCP or UNIX domain socket address on which an HTTP server listens.
type BindAddr interface {
	// Addr returns the bind address string ("host:port" or "unix:/path").
	Addr() string

	// IsUnix reports whether the address targets a UNIX domain socket.
	IsUnix() bool
	// ExtractUnixSocketPath returns the filesystem path for a UNIX socket address.
	ExtractUnixSocketPath() (string, error)
	// UnixSocketMode returns the octal file permission bits to apply to the UNIX socket file.
	UnixSocketMode() (int, error)
}

// Start initializes and runs an HTTP server bound to bindAddr until ctx is canceled or an error occurs.
func Start(ctx context.Context, bindAddr BindAddr, opts ...ServerOpt) error {
	if value.IsNil(bindAddr) {
		return fmt.Errorf("bind address is nil")
	}

	addr := bindAddr.Addr()
	if addr == "" {
		return fmt.Errorf("bind address is empty")
	}

	serverOpts := newServerOpts()

	for _, o := range opts {
		o(serverOpts)
	}

	loggerParams := log.NewInitParams(addr, logDataConsumer)
	if serverOpts.noAccessLogs {
		loggerParams.WithNoAccessLogs()
	}

	logger := log.InitLog(loggerParams, serverOpts.parentLogger)

	mParams := newMiddleWareParams(serverOpts, logger)

	handler := getHandler(mParams, addr)

	s, err := newServer(bindAddr, handler, logger, serverOpts)
	if err != nil {
		return err
	}

	return s.start(ctx)
}

// StartTopLevel runs [Start] with a context that cancels automatically on SIGINT or SIGTERM.
func StartTopLevel(root context.Context, bindAddr BindAddr, opts ...ServerOpt) error {
	ctx, cancel := HandleTermSignalsCtx(root)

	defer cancel()

	return Start(ctx, bindAddr, opts...)
}

// HandleTermSignalsCtx returns a derived context that is canceled when os.Interrupt or syscall.SIGTERM arrives.
func HandleTermSignalsCtx(root context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(
		root,
		os.Interrupt,
		syscall.SIGTERM,
	)
}

func logDataConsumer(r *http.Request) log.RequestData {
	data, _ := middleware.GetServerData(r)
	return data
}

func appendErr(err error, f string, args ...any) error {
	curErr := fmt.Errorf(f, args...)
	if err != nil {
		return fmt.Errorf("%v\n%v", err, curErr)
	}

	return curErr
}
