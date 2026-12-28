// Copyright 2026
// license that can be found in the LICENSE file.

package health

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/name212/netpacket/l7/http/client"
	"github.com/name212/netpacket/l7/http/log"
	"github.com/name212/netpacket/l7/http/server"
	"github.com/name212/netpacket/l7/params/bind"
	l7url "github.com/name212/netpacket/l7/url"
)

// Default User-Agent and environment variable names controlling TLS and path prefix in health check subcommands.
const (
	DefaultUserAgent     = "health-checker/0.0"
	HTTPSEnableEnvName   = "__HEALTH_CHECK_HTTPS"
	HTTPSEnvEnvName      = "__HEALTH_CHECK_HTTPS_ENV_NAME"
	PathPrefixEnvName    = "__HEALTH_CHECK_PATH_PREFIX"
	PathPrefixEnvEnvName = "__HEALTH_CHECK_PATH_PREFIX_ENV_NAME"
)

var (
	timeoutOpt  = client.WithTimeout(3 * time.Second)
	insecureOpt = client.WithInsecure()
	httpsOpt    = client.WithHTTPS()
)

func doHealth(ctx context.Context, addr *bind.Addr, path string, opts ...HealthRequestOpt) error {
	opt := &HealthRequestOpts{
		userAgent: DefaultUserAgent,
	}

	for _, o := range opts {
		o(opt)
	}

	l, msg := getLogger(path, opt.logger)

	userAgentOpt := client.WithUserAgent(opt.userAgent)

	cOpts := []client.RequestOpt{
		userAgentOpt,
		timeoutOpt,
		client.WithLogger(l),
	}

	if opt.https {
		cOpts = append(cOpts, httpsOpt, insecureOpt)
	}

	fullPath := l7url.PrependPathPrefix(path, opt.pathPrefix)

	err := client.Head(ctx, addr, fullPath, cOpts...)
	if err != nil {
		return fmt.Errorf("server '%s' is not %s: %w", addr.Addr(), msg, err)
	}

	return nil
}

func doHealthAsCmd(p *bind.AddrParams, cmdName, path string, logger []*slog.Logger) {
	if len(os.Args) < 2 || os.Args[1] != cmdName {
		return
	}

	f, err := bind.InitBindFlags(p)
	if err != nil {
		logAndExitError(path, err, logger)
		return
	}

	flag.Parse()

	addr, err := bind.GetBindAddress(f)
	if err != nil {
		logAndExitError(path, err, logger)
		return
	}

	ctx, cancel := server.HandleTermSignalsCtx(context.Background())
	defer cancel()

	opts := []HealthRequestOpt{
		withLoggers(logger),
	}

	opts = fillHTTPSOpts(opts)
	opts = fillPathPrefixOpts(opts)

	if err := doHealth(ctx, addr, path, opts...); err != nil {
		logAndExitError(path, err, logger)
		return
	}

	logAndExitOK(path, logger)
}

func logAndExitError(path string, err error, logger []*slog.Logger) {
	l, msg := getLogger(path, logger)

	if l != nil {
		l.Error(
			fmt.Sprintf("%s command failed", msg),
			slog.String(log.ErrAttr, err.Error()),
		)
	} else {
		fmt.Fprintf(os.Stderr, "%s command failed: %v\n", msg, err)
	}

	os.Exit(1)
}

func logAndExitOK(path string, logger []*slog.Logger) {
	l, msg := getLogger(path, logger)

	if l != nil {
		l.Info(msg)
	} else {
		fmt.Fprintf(os.Stderr, "%s\n", msg)
	}

	os.Exit(0)
}

func getLogger(path string, logger []*slog.Logger) (*slog.Logger, string) {
	var l *slog.Logger
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}

	return l, getMsg(path)
}

func getMsg(path string) string {
	msg := "health"
	if path == server.ReadyZPath {
		msg = "ready"
	}

	return msg
}

func isEnvTrue(v string) bool {
	if v == "" {
		return false
	}

	v = strings.ToLower(v)

	return v == "true" || v == "1"
}

func fillHTTPSOpts(opts []HealthRequestOpt) []HealthRequestOpt {
	if e := os.Getenv(HTTPSEnableEnvName); isEnvTrue(e) {
		return append(opts, WithHTTPS())
	}

	if envName := os.Getenv(HTTPSEnvEnvName); envName != "" {
		if e := os.Getenv(envName); isEnvTrue(e) {
			return append(opts, WithHTTPS())
		}
	}

	return opts
}

func fillPathPrefixOpts(opts []HealthRequestOpt) []HealthRequestOpt {
	if prefix := os.Getenv(PathPrefixEnvName); prefix != "" {
		return append(opts, WithPathPrefix(prefix))
	}

	if envName := os.Getenv(PathPrefixEnvEnvName); envName != "" {
		if prefix := os.Getenv(envName); prefix != "" {
			return append(opts, WithPathPrefix(prefix))
		}
	}

	return opts
}
