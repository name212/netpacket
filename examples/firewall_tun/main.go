// Copyright 2026
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/name212/netpacket/host"
	"github.com/name212/netpacket/host/firewall"
	"github.com/name212/netpacket/host/route"
	"github.com/name212/netpacket/host/tun"
)

const (
	bypassFWMark      uint32 = 0x100
	bypassRouteTable  int    = 100
	tunnelRouteMetric int    = 50
)

const sampleBypassV4Set = `
# IPv4 destinations that must bypass the tunnel and go via the default physical interface
elements = {
	1.1.1.1/32,
	8.8.8.8/32,
	192.168.0.0/16
}
`

const sampleBlockedSrcV4Set = `
# Example abusive source networks to drop on ingress
elements = {
	198.51.100.0/24,
	203.0.113.42/32
}
`

type cleanupStep struct {
	name string
	fn   func(context.Context) error
}

type rollbackStack struct {
	steps    []cleanupStep
	disabled bool
}

func (s *rollbackStack) push(name string, fn func(context.Context) error) {
	s.steps = append(s.steps, cleanupStep{name: name, fn: fn})
}

func (s *rollbackStack) run(logger *slog.Logger) {
	if s.disabled || len(s.steps) == 0 {
		return
	}

	cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for i := len(s.steps) - 1; i >= 0; i-- {
		step := s.steps[i]
		if err := step.fn(cleanupCtx); err != nil {
			logger.Error("rollback step failed",
				slog.String("step", step.name),
				slog.String("error", err.Error()),
			)
		} else {
			logger.Debug("rollback step succeeded", slog.String("step", step.name))
		}
	}
}

func main() {
	var (
		mode       = flag.String("mode", "runtime", "Firewall mode: runtime or persistent")
		persistDir = flag.String("persist-dir", "/tmp/netpacket-nft-example", "Directory for persistent .nft files when -mode=persistent")
		tunIndex   = flag.Int("tun-index", 9, "TUN device index (e.g. 9 -> tun9)")
		keep       = flag.Bool("keep", false, "Keep active TUN interface, routes, and firewall rules if setup succeeds")
	)
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	if err := run(logger, *mode, *persistDir, *tunIndex, *keep); err != nil {
		logger.Error("example failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(logger *slog.Logger, mode, persistDir string, tunIndex int, keep bool) error {
	ctx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var rb rollbackStack
	defer rb.run(logger)

	// 1. Discover the current default uplink interface before altering routes.
	defaultIface, err := host.DefaultNetInterface(ctx)
	if err != nil {
		return fmt.Errorf("detect default network interface: %w", err)
	}
	logger.Info("detected default uplink interface",
		slog.String("iface", defaultIface.Name),
		slog.String("v4_addr", defaultIface.V4Addr.String()),
	)

	// 2. Create or update the TUN interface (e.g., for `ssh -w <tunIndex>:...`).
	tunDev, err := tun.CreateOrUpdateTunNetInterface(ctx, tun.NewTunOpts(
		tun.WithUpstream(netip.MustParseAddr("10.200.0.1"), netip.MustParsePrefix("10.200.0.0/24")),
		tun.WithMTU(1420),
	), tunIndex)
	if err != nil {
		return fmt.Errorf("create TUN interface: %w", err)
	}
	rb.push("destroy tun interface "+tunDev.Name, func(c context.Context) error {
		return tun.DestroyTunNetInterfaceByName(c, tunDev.Name)
	})

	logger.Info("TUN interface ready",
		slog.String("name", tunDev.Name),
		slog.Int("tun_index", tunDev.TunIndex),
		slog.String("bind_prefix", tunDev.BindPrefix.String()),
	)

	// 3. Configure split-tunneling routes:
	//    - Table 100 (used by `ip rule add fwmark 0x100 lookup 100`) sends marked bypass traffic via defaultIface.
	//    - Main table gets a lower-metric default route via tunDev so all unmarked traffic enters the tunnel.
	bypassDefaultRoute := route.Route{
		Dst:      netip.MustParsePrefix("0.0.0.0/0"),
		OutIface: defaultIface.Name,
		Table:    bypassRouteTable,
	}
	if err := route.ReplaceRoute(ctx, bypassDefaultRoute); err != nil {
		return fmt.Errorf("install bypass default route: %w", err)
	}
	rb.push("delete bypass default route", func(c context.Context) error {
		return route.DeleteRoute(c, bypassDefaultRoute)
	})

	tunnelDefaultRoute := route.Route{
		Dst:      netip.MustParsePrefix("0.0.0.0/0"),
		OutIface: tunDev.Name,
		Priority: tunnelRouteMetric,
	}
	if err := route.ReplaceRoute(ctx, tunnelDefaultRoute); err != nil {
		return fmt.Errorf("install tunnel default route: %w", err)
	}
	rb.push("delete tunnel default route", func(c context.Context) error {
		return route.DeleteRoute(c, tunnelDefaultRoute)
	})

	logger.Info("installed split-tunnel routes",
		slog.String("tunnel_iface", tunDev.Name),
		slog.String("bypass_iface", defaultIface.Name),
		slog.Int("bypass_table", bypassRouteTable),
	)

	// 4. Initialize host/firewall (runtime or persistent) with structured slog logger.
	fwOpts := []firewall.FirewallOpt{
		firewall.WithLogger(logger),
	}

	var fw firewall.Firewall
	switch mode {
	case "runtime":
		fw, err = firewall.NewRuntimeFirewall(fwOpts...)
	case "persistent":
		fw, err = firewall.NewPersistentFirewall(persistDir, fwOpts...)
	default:
		return fmt.Errorf("unsupported -mode %q (want runtime or persistent)", mode)
	}
	if err != nil {
		return fmt.Errorf("initialize firewall: %w", err)
	}

	// 5. Load IP sets from `elements = { ... }` inputs and attach destination mark + source drop rules.
	if err := fw.UpsertIPSet(ctx, "bypass_v4", firewall.IPFamilyV4, strings.NewReader(sampleBypassV4Set)); err != nil {
		return fmt.Errorf("upsert bypass_v4 set: %w", err)
	}
	rb.push("delete ipset bypass_v4", func(c context.Context) error {
		return fw.DeleteIPSet(c, "bypass_v4")
	})

	if err := fw.SetDestRule(ctx, firewall.DestRule{
		Name:      "mark_bypass_v4",
		SetName:   "bypass_v4",
		Family:    firewall.IPFamilyV4,
		FWMark:    bypassFWMark,
		Direction: firewall.DirectionEgress,
	}); err != nil {
		return fmt.Errorf("set destination bypass rule: %w", err)
	}
	rb.push("delete rule mark_bypass_v4", func(c context.Context) error {
		return fw.DeleteRule(c, "mark_bypass_v4")
	})

	if err := fw.UpsertIPSet(ctx, "blocked_src_v4", firewall.IPFamilyV4, strings.NewReader(sampleBlockedSrcV4Set)); err != nil {
		return fmt.Errorf("upsert blocked_src_v4 set: %w", err)
	}
	rb.push("delete ipset blocked_src_v4", func(c context.Context) error {
		return fw.DeleteIPSet(c, "blocked_src_v4")
	})

	if err := fw.SetSrcRule(ctx, firewall.SrcRule{
		Name:      "drop_blocked_src_v4",
		SetName:   "blocked_src_v4",
		Family:    firewall.IPFamilyV4,
		Action:    firewall.ActionDrop,
		Direction: firewall.DirectionIngress,
	}); err != nil {
		return fmt.Errorf("set source drop rule: %w", err)
	}
	rb.push("delete rule drop_blocked_src_v4", func(c context.Context) error {
		return fw.DeleteRule(c, "drop_blocked_src_v4")
	})

	logger.Info("firewall sets and rules applied successfully",
		slog.String("mode", mode),
		slog.Uint64("fwmark", uint64(bypassFWMark)),
	)

	if keep {
		rb.disabled = true
		logger.Info("keeping active TUN device, routes, and firewall configuration (-keep=true)")
	}

	return nil
}
