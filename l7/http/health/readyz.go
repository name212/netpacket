// Copyright 2026
// license that can be found in the LICENSE file.

package health

import (
	"context"
	"log/slog"

	"github.com/name212/netpacket/l7/http/server"
	"github.com/name212/netpacket/l7/params/bind"
)

// ReadyCmd is the default CLI subcommand name handled by [DoReadyZCmd].
const ReadyCmd = "_ready"

// DoReadyZ sends an HTTP HEAD request to [server.ReadyZPath] on addr.
func DoReadyZ(ctx context.Context, addr *bind.Addr, opts ...HealthRequestOpt) error {
	return doHealth(ctx, addr, server.ReadyZPath, opts...)
}

// DoReadyZFromFlags resolves the target address from f and probes the server.
func DoReadyZFromFlags(ctx context.Context, f *bind.AddrFlags, logger ...*slog.Logger) error {
	addr, err := bind.GetBindAddress(f)
	if err != nil {
		return err
	}

	return DoHealthZ(ctx, addr, withLoggers(logger))
}

// DoReadyZAsCmd executes a readiness check and exits the process if os.Args[1] matches cmdName.
func DoReadyZAsCmd(p *bind.AddrParams, cmdName string, logger ...*slog.Logger) {
	doHealthAsCmd(p, cmdName, server.ReadyZPath, logger)
}

// DoReadyZCmd executes a readiness check and exits the process if os.Args[1] is [ReadyCmd].
func DoReadyZCmd(p *bind.AddrParams, logger ...*slog.Logger) {
	DoReadyZAsCmd(p, ReadyCmd, logger...)
}
