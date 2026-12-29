// Copyright 2026
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/netip"

	"github.com/name212/netpacket/host"
	"github.com/name212/netpacket/host/route"
	"github.com/name212/netpacket/host/tun"
)

func main() {
	ctx := context.Background()

	// Upstream tunnel parameters (for example, received from a control-plane API)
	upstreamAddr := netip.MustParseAddr("10.0.1.1")
	upstreamNet := netip.MustParsePrefix("10.0.1.1/24")

	opts := tun.NewTunOpts(
		// Local IP (10.0.1.2/24) is allocated automatically from upstreamNet
		tun.WithUpstream(upstreamAddr, upstreamNet),
		tun.WithMTU(1420),
		tun.WithRoutes(route.Route{
			Dst: netip.MustParsePrefix("10.200.0.0/16"),
			Gw:  upstreamAddr,
		}),
	)

	// 1. Create (or idempotently verify) persistent TUN device (auto-allocates free tunN index)
	created, err := tun.CreateTunNetInterface(ctx, opts)
	if err != nil {
		log.Fatal(err)
	}

	// 2. Inspect created interface characteristics (TunIndex can be passed directly to `ssh -w <TunIndex>:...`)
	fmt.Printf("Created TUN: name=%s, index=%d, dev=%s, bind=%s\n",
		created.Name, created.TunIndex, created.DevPath, created.BindPrefix)

	if created.Interface != nil {
		fmt.Printf("Interface details: state=%s, mtu=%d, v4=%s\n",
			created.Interface.State, created.Interface.MTU, created.Interface.V4Addr)
	}

	// 3. Destroy the TUN interface by its numeric index
	if err := tun.DestroyTunNetInterfaceByIndex(ctx, created.TunIndex); err != nil {
		log.Fatal(err)
	}

	// 4. Verify that the interface no longer exists in the system
	_, err = host.FindNetInterfaceByName(ctx, created.Name)
	switch {
	case errors.Is(err, host.ErrNotFound):
		fmt.Printf("Verified: interface %s has been removed\n", created.Name)
	case err != nil:
		log.Fatal(err)
	default:
		log.Fatalf("Unexpected: interface %s still exists", created.Name)
	}
}
