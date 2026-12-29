// Copyright 2026
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"log"
	"net/netip"

	"github.com/name212/netpacket/host"
)

func main() {
	ctx := context.Background()

	defIface, err := host.DefaultNetInterface(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Default interface: %s (up=%v, v4=%s, defaultV4=%v, defaultV6=%v)\n",
		defIface.Name, defIface.IsUp(), defIface.V4Addr, defIface.IsDefaultV4, defIface.IsDefaultV6)

	target := netip.MustParseAddr("8.8.8.8")
	fmt.Printf("Can route %s via %s: %v\n", target, defIface.Name, defIface.CanRouted(target))

	ifaces, err := host.NetInterfaces(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("List all:\n")

	for _, i := range ifaces {
		fmt.Printf("interface: %s (up=%v, v4=%s, v6=%s defaultV4=%v, defaultV6=%v, mtu=%d)\n",
			i.Name, i.IsUp(), i.V4Addr, i.V6Addr, i.IsDefaultV4, i.IsDefaultV6, i.MTU)
	}
}
