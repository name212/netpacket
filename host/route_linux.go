// Copyright 2026
// license that can be found in the LICENSE file.

//go:build linux

package host

import (
	"context"
	"fmt"

	"github.com/name212/netpacket/host/iface"
	"github.com/name212/netpacket/host/route"
)

func findDefaultInterfaceIndices(ctx context.Context, byIndex map[int]*iface.NetInterface) (int, int, error) {
	isUp := func(ifIndex int) bool {
		return isInterfaceUpByIndex(ifIndex, byIndex)
	}

	v4Idx, err := route.DefaultRouteIfIndex(ctx, false, isUp)
	if err != nil {
		return 0, 0, fmt.Errorf("detect ipv4 default route: %w", err)
	}

	v6Idx, err := route.DefaultRouteIfIndex(ctx, true, isUp)
	if err != nil {
		return 0, 0, fmt.Errorf("detect ipv6 default route: %w", err)
	}

	return v4Idx, v6Idx, nil
}

func isInterfaceUpByIndex(ifIndex int, byIndex map[int]*iface.NetInterface) bool {
	if ifIndex <= 0 {
		return false
	}

	iface, ok := byIndex[ifIndex]
	return ok && iface != nil && iface.IsUp()
}
