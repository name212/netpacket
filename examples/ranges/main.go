// Copyright 2026
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"log"
	"net/netip"

	"github.com/name212/netpacket/net/packet/ip"
)

func main() {
	start := netip.MustParseAddr("192.168.1.10")
	end := netip.MustParseAddr("192.168.1.23")

	subnets, err := ip.SplitRangeToSubnets(start, end)
	if err != nil {
		log.Fatal(err)
	}

	for prefix := range subnets {
		fmt.Println(prefix) // 192.168.1.10/31, 192.168.1.12/30, 192.168.1.16/29
	}
}
