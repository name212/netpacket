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
	"strings"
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

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	var (
		mode       = flag.String("mode", "runtime", "Firewall mode: runtime or persistent")
		persistDir = flag.String("persist-dir", "/tmp/netpacket-nft-example", "Directory for persistent .nft files when -mode=persistent")
		tunIndex   = flag.Int("tun-index", 9, "TUN device index (e.g. 9 -> tun9)")
		keep       = flag.Bool("keep", false, "Do not clean up TUN interface, routes, and firewall rules on exit")
	)
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 1. Discover the current default uplink interface before altering routes.
	defaultIface, err := host.DefaultNetInterface(ctx)
	if err != nil {
		logger.Error("failed to detect default network interface", slog.String("error", err.Error()))
		return err
	}

	logger.Info("detected default uplink interface",
		slog.String("iface", defaultIface.Name),
		slog.String("v4_addr", defaultIface.V4Addr.String()),
	)

	// 2. Create or update the TUN interface (e.g., for `ssh -w <tunIndex>:...`).
	tunDev, err := tun.CreateOrUpdateTunNetInterface(ctx, tun.NewTunOpts(
		tun.WithUpstream(netip.MustParseAddr("10.200.0.1"), netip.MustParsePrefix("10.200.0.0/24")),
		tun.WithMTU(1420),
	), *tunIndex)
	if err != nil {
		logger.Error("failed to create TUN interface", slog.String("error", err.Error()))
		return err
	}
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
		logger.Error("failed to install bypass default route", slog.String("error", err.Error()))
		return err
	}

	tunnelDefaultRoute := route.Route{
		Dst:      netip.MustParsePrefix("0.0.0.0/0"),
		OutIface: tunDev.Name,
		Priority: tunnelRouteMetric,
	}
	if err := route.ReplaceRoute(ctx, tunnelDefaultRoute); err != nil {
		logger.Error("failed to install tunnel default route", slog.String("error", err.Error()))
		return err
	}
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
	switch *mode {
	case "runtime":
		fw, err = firewall.NewRuntimeFirewall(fwOpts...)
	case "persistent":
		fw, err = firewall.NewPersistentFirewall(*persistDir, fwOpts...)
	default:
		err = fmt.Errorf("unsupported -mode %q (want runtime or persistent)", *mode)
	}
	if err != nil {
		logger.Error("failed to initialize firewall", slog.String("error", err.Error()))
		return err
	}

	// 5. Load IP sets from `elements = { ... }` inputs and attach destination mark + source drop rules.
	if err := fw.UpsertIPSet(ctx, "bypass_v4", firewall.IPFamilyV4, strings.NewReader(sampleBypassV4Set)); err != nil {
		logger.Error("failed to upsert bypass_v4 set", slog.String("error", err.Error()))
		return err
	}

	if err := fw.SetDestRule(ctx, firewall.DestRule{
		Name:      "mark_bypass_v4",
		SetName:   "bypass_v4",
		Family:    firewall.IPFamilyV4,
		FWMark:    bypassFWMark,
		Direction: firewall.DirectionEgress,
	}); err != nil {
		logger.Error("failed to set destination bypass rule", slog.String("error", err.Error()))
		return err
	}

	if err := fw.UpsertIPSet(ctx, "blocked_src_v4", firewall.IPFamilyV4, strings.NewReader(sampleBlockedSrcV4Set)); err != nil {
		logger.Error("failed to upsert blocked_src_v4 set", slog.String("error", err.Error()))
		return err
	}

	if err := fw.SetSrcRule(ctx, firewall.SrcRule{
		Name:      "drop_blocked_src_v4",
		SetName:   "blocked_src_v4",
		Family:    firewall.IPFamilyV4,
		Action:    firewall.ActionDrop,
		Direction: firewall.DirectionIngress,
	}); err != nil {
		logger.Error("failed to set source drop rule", slog.String("error", err.Error()))
		return err
	}

	logger.Info("firewall sets and rules applied successfully",
		slog.String("mode", *mode),
		slog.Uint64("fwmark", uint64(bypassFWMark)),
	)

	if *keep {
		logger.Info("keeping active TUN device, routes, and firewall configuration (-keep=true)")
		return nil
	}

	// 6. Tear down rules, IP sets, routes, and TUN interface cleanly.
	if err := fw.DeleteRule(ctx, "mark_bypass_v4"); err != nil {
		logger.Error("failed to delete mark_bypass_v4 rule", slog.String("error", err.Error()))
	}
	if err := fw.DeleteRule(ctx, "drop_blocked_src_v4"); err != nil {
		logger.Error("failed to delete drop_blocked_src_v4 rule", slog.String("error", err.Error()))
	}
	if err := fw.DeleteIPSet(ctx, "bypass_v4"); err != nil {
		logger.Error("failed to delete bypass_v4 set", slog.String("error", err.Error()))
	}
	if err := fw.DeleteIPSet(ctx, "blocked_src_v4"); err != nil {
		logger.Error("failed to delete blocked_src_v4 set", slog.String("error", err.Error()))
	}

	_ = route.DeleteRoute(ctx, tunnelDefaultRoute)
	_ = route.DeleteRoute(ctx, bypassDefaultRoute)

	if err := tun.DestroyTunNetInterfaceByName(ctx, tunDev.Name); err != nil {
		logger.Error("failed to destroy TUN interface", slog.String("error", err.Error()))
		return err
	}

	logger.Info("cleanup completed successfully")

	return nil
}
