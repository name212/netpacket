// Copyright 2026
// license that can be found in the LICENSE file.

package health

import (
	"context"
	"log/slog"

	"github.com/name212/netpacket/l7/http/server"
	"github.com/name212/netpacket/l7/params/bind"
)

// HealthCmd is the default CLI subcommand name handled by [DoHealthZCmd].
const HealthCmd = "_health"

// DoHealthZ sends an HTTP HEAD request to [server.HealthZPath] on addr.
func DoHealthZ(ctx context.Context, addr *bind.Addr, opts ...HealthRequestOpt) error {
	return doHealth(ctx, addr, server.HealthZPath, opts...)
}

// DoHealthZFromFlags resolves the target address from f and calls [DoHealthZ].
func DoHealthZFromFlags(ctx context.Context, f *bind.AddrFlags, logger ...*slog.Logger) error {
	addr, err := bind.GetBindAddress(f)
	if err != nil {
		return err
	}

	return DoHealthZ(ctx, addr, withLoggers(logger))
}

// DoHealthZAsCmd executes a health check and exits the process if os.Args[1] matches cmdName.
func DoHealthZAsCmd(p *bind.AddrParams, cmdName string, logger ...*slog.Logger) {
	doHealthAsCmd(p, cmdName, server.HealthZPath, logger)
}

// DoHealthZCmd executes a health check and exits the process if os.Args[1] is [HealthCmd].
func DoHealthZCmd(p *bind.AddrParams, logger ...*slog.Logger) {
	DoHealthZAsCmd(p, HealthCmd, logger...)
}
