// Copyright 2026
// license that can be found in the LICENSE file.

package server

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"sync"

	"github.com/name212/netpacket/l7/params/bind"
)

// StartAllServers pairs a resolved [BindAddr] with server options for [StartAll].
type StartAllServers struct {
	// BindAddr is the listener address for this server instance.
	BindAddr BindAddr
	// Opts configures this server instance.
	Opts []ServerOpt
}

// StartAllServerFlags pairs parsed [bind.AddrFlags] with server options for [StartAllFromFlags].
type StartAllServerFlags struct {
	// BindFlags holds initialized CLI bind flags for this server instance.
	BindFlags *bind.AddrFlags
	// Opts configures this server instance.
	Opts []ServerOpt
}

// StartAllServerParams pairs [bind.AddrParams] definitions with server options for [StartAllFromParams].
type StartAllServerParams struct {
	// BindFlags defines CLI flag and environment names for this server instance.
	BindFlags *bind.AddrParams
	// Opts configures this server instance.
	Opts []ServerOpt
}

// StartFromParsedFlags resolves a [BindAddr] from bindFlags and starts the server.
func StartFromParsedFlags(root context.Context, bindFlags *bind.AddrFlags, opts ...ServerOpt) error {
	bindAddr, err := bind.GetBindAddress(bindFlags)
	if err != nil {
		return err
	}

	return Start(root, bindAddr, opts...)
}

// StartTopLevelFromParsedFlags runs [StartFromParsedFlags] with SIGINT/SIGTERM cancellation.
func StartTopLevelFromParsedFlags(root context.Context, bindFlags *bind.AddrFlags, opts ...ServerOpt) error {
	ctx, cancel := HandleTermSignalsCtx(root)

	defer cancel()

	return StartFromParsedFlags(ctx, bindFlags, opts...)
}

// StartTopLevelFromFlagsSet initializes bind flags on set, parses flags, and runs [StartTopLevelFromParsedFlags].
func StartTopLevelFromFlagsSet(root context.Context, bindParams *bind.AddrParams, set *flag.FlagSet, opts ...ServerOpt) error {
	bindFlags, err := bind.InitBindFlags(bindParams, set)
	if err != nil {
		return err
	}

	flag.Parse()

	return StartTopLevelFromParsedFlags(root, bindFlags, opts...)
}

// StartFromFlags initializes bind flags on [flag.CommandLine], parses flags, and runs [StartFromParsedFlags].
func StartFromFlags(root context.Context, bindParams *bind.AddrParams, opts ...ServerOpt) error {
	bindFlags, err := bind.InitBindFlags(bindParams, nil)
	if err != nil {
		return err
	}

	flag.Parse()

	return StartFromParsedFlags(root, bindFlags, opts...)
}

// StartTopLevelFromFlags runs [StartTopLevelFromFlagsSet] using [flag.CommandLine].
func StartTopLevelFromFlags(root context.Context, bindParams *bind.AddrParams, opts ...ServerOpt) error {
	return StartTopLevelFromFlagsSet(root, bindParams, nil, opts...)
}

// StartAll concurrently runs all configured servers and cancels the group if any server exits with an error.
func StartAll(root context.Context, wgLogger *slog.Logger, servers ...StartAllServers) error {
	serversCount := len(servers)

	if serversCount == 0 {
		return fmt.Errorf("cannot pass any servers to StartAll")
	}

	type result struct {
		bindAddr string
		err      error
	}

	ctx, cancel := context.WithCancel(root)

	canceler := newCanceler(cancel)

	resultsCh := make(chan *result, serversCount)

	for _, s := range servers {
		go func() {
			err := Start(ctx, s.BindAddr, s.Opts...)
			if err != nil {
				wgLogger.Error("Server returns error. Stop all...", slog.String("bind_addr", s.BindAddr.Addr()))
				canceler.do()
			}

			resultsCh <- &result{
				bindAddr: s.BindAddr.Addr(),
				err:      err,
			}
		}()
	}

	results := make([]*result, 0, serversCount)

	for r := range resultsCh {
		results = append(results, r)
		if len(results) == serversCount {
			break
		}
	}

	close(resultsCh)

	var serversErr error

	for _, r := range results {
		if r.err == nil {
			continue
		}

		curErr := fmt.Errorf("  bind address %s -> %v", r.bindAddr, r.err)
		if serversErr == nil {
			serversErr = curErr
			continue
		}

		serversErr = fmt.Errorf("%v\n%v", serversErr, curErr)
	}

	if serversErr != nil {
		return fmt.Errorf("some servers returns error:\n%v", serversErr)
	}

	return nil
}

// StartAllTopLevel runs [StartAll] with SIGINT/SIGTERM signal cancellation.
func StartAllTopLevel(root context.Context, wgLogger *slog.Logger, servers ...StartAllServers) error {
	ctx, cancel := HandleTermSignalsCtx(root)
	defer cancel()

	return StartAll(ctx, wgLogger, servers...)
}

// StartAllFromFlagsTopLevel runs [StartAllFromFlags] with SIGINT/SIGTERM signal cancellation.
func StartAllFromFlagsTopLevel(root context.Context, wgLogger *slog.Logger, servers ...StartAllServerFlags) error {
	ctx, cancel := HandleTermSignalsCtx(root)
	defer cancel()

	return StartAllFromFlags(ctx, wgLogger, servers...)
}

// StartAllFromFlags resolves bind addresses from flags for each server and runs [StartAll].
func StartAllFromFlags(root context.Context, wgLogger *slog.Logger, servers ...StartAllServerFlags) error {
	serversCount := len(servers)

	if serversCount == 0 {
		return fmt.Errorf("cannot pass any servers to StartAllFromFlags")
	}

	var flagsErr error

	binds := make([]StartAllServers, 0, serversCount)

	for i, s := range servers {
		bindAddr, err := bind.GetBindAddress(s.BindFlags)
		if err != nil {
			flagsErr = appendErr(flagsErr, "  cannot extract bind addr for server %d: %v", i, err)
			continue
		}

		binds = append(binds, StartAllServers{
			BindAddr: bindAddr,
			Opts:     s.Opts,
		})
	}

	if flagsErr != nil {
		return fmt.Errorf("bind addresses extract errors:\n%v", flagsErr)
	}

	return StartAll(root, wgLogger, binds...)
}

// StartAllFromParams initializes bind flags from params, parses [flag.CommandLine], and runs [StartAllFromFlags].
func StartAllFromParams(root context.Context, wgLogger *slog.Logger, servers ...StartAllServerParams) error {
	serversCount := len(servers)

	if serversCount == 0 {
		return fmt.Errorf("cannot pass any servers to StartAllFromParams")
	}

	var flagsErr error

	flags := make([]StartAllServerFlags, 0, serversCount)

	for i, s := range servers {
		f, err := bind.InitBindFlags(s.BindFlags)
		if err != nil {
			flagsErr = appendErr(flagsErr, "  cannot extract bind addr for server %d: %v", i, err)
			continue
		}

		flags = append(flags, StartAllServerFlags{
			BindFlags: f,
			Opts:      s.Opts,
		})
	}

	if flagsErr != nil {
		return fmt.Errorf("bind addresses init flags errors:\n%v", flagsErr)
	}

	flag.Parse()

	return StartAllFromFlags(root, wgLogger, flags...)
}

// StartAllFromParamsTopLevel runs [StartAllFromParams] with SIGINT/SIGTERM signal cancellation.
func StartAllFromParamsTopLevel(root context.Context, wgLogger *slog.Logger, servers ...StartAllServerParams) error {
	ctx, cancel := HandleTermSignalsCtx(root)
	defer cancel()

	return StartAllFromParams(ctx, wgLogger, servers...)
}

type canceler struct {
	mu     sync.Mutex
	cancel context.CancelFunc
}

func newCanceler(cancel context.CancelFunc) *canceler {
	return &canceler{
		cancel: cancel,
	}
}

func (c *canceler) do() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cancel == nil {
		return
	}

	c.cancel()
	c.cancel = nil
}
