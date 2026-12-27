// Copyright 2026
// license that can be found in the LICENSE file.

//go:build linux

package device

import (
	"context"
	"fmt"
	"math"
	"syscall"
)

const sizeofRtMsg = syscall.SizeofRtMsg

type defaultRouteCandidate struct {
	ifIndex  int
	priority uint32
	table    uint32
}

// findDefaultInterfaceIndices returns the output interface indices for IPv4 and IPv6 default routes.
// A returned index <= 0 indicates that no default route exists for that address family.
func findDefaultInterfaceIndices(ctx context.Context, nl *netlinkSocket) (int, int, error) {
	v4Idx, err := findDefaultRouteIfIndex(ctx, nl, syscall.AF_INET)
	if err != nil {
		return 0, 0, fmt.Errorf("detect ipv4 default route: %w", err)
	}

	v6Idx, err := findDefaultRouteIfIndex(ctx, nl, syscall.AF_INET6)
	if err != nil {
		return 0, 0, fmt.Errorf("detect ipv6 default route: %w", err)
	}

	return v4Idx, v6Idx, nil
}

func findDefaultRouteIfIndex(ctx context.Context, nl *netlinkSocket, family uint8) (int, error) {
	msgs, err := nl.dump(ctx, syscall.RTM_GETROUTE, family)
	if err != nil {
		return 0, err
	}

	var best *defaultRouteCandidate

	for _, m := range msgs {
		if m.Header.Type != syscall.RTM_NEWROUTE {
			continue
		}

		cand, ok, err := parseDefaultRouteCandidate(m.Data, family)
		if err != nil {
			return 0, err
		}
		if !ok {
			continue
		}

		if best == nil || isBetterDefaultRoute(cand, *best) {
			c := cand
			best = &c
		}
	}

	if best == nil {
		return 0, nil
	}

	return best.ifIndex, nil
}

func parseDefaultRouteCandidate(data []byte, expectedFamily uint8) (defaultRouteCandidate, bool, error) {
	if len(data) < sizeofRtMsg {
		return defaultRouteCandidate{}, false, fmt.Errorf("short rtmsg: %d < %d", len(data), sizeofRtMsg)
	}

	family := data[0]
	dstLen := data[1]
	table := uint32(data[4])
	routeType := data[7]
	flags := nativeEndian.Uint32(data[8:12])

	if family != expectedFamily {
		return defaultRouteCandidate{}, false, nil
	}

	// Default route has destination prefix length 0 and unicast route type.
	if dstLen != 0 || routeType != syscall.RTN_UNICAST {
		return defaultRouteCandidate{}, false, nil
	}

	// Skip cloned/cached routes.
	if flags&syscall.RTM_F_CLONED != 0 {
		return defaultRouteCandidate{}, false, nil
	}

	attrs, err := parseRtAttrs(data[sizeofRtMsg:])
	if err != nil {
		return defaultRouteCandidate{}, false, err
	}

	cand := defaultRouteCandidate{
		priority: math.MaxUint32,
		table:    table,
	}

	hasDst := false

	for _, attr := range attrs {
		switch attr.typ {
		case syscall.RTA_DST:
			hasDst = true
		case syscall.RTA_OIF:
			if len(attr.data) >= 4 {
				cand.ifIndex = int(nativeEndian.Uint32(attr.data[:4]))
			}
		case syscall.RTA_PRIORITY:
			if len(attr.data) >= 4 {
				cand.priority = nativeEndian.Uint32(attr.data[:4])
			}
		case rtaTable:
			if len(attr.data) >= 4 {
				cand.table = nativeEndian.Uint32(attr.data[:4])
			}
		}
	}

	if hasDst || cand.ifIndex <= 0 {
		return defaultRouteCandidate{}, false, nil
	}

	// Restrict to the main routing table unless no main route exists.
	if cand.table != rtTableMain && cand.table != syscall.RT_TABLE_DEFAULT {
		return defaultRouteCandidate{}, false, nil
	}

	return cand, true, nil
}

func isBetterDefaultRoute(a, b defaultRouteCandidate) bool {
	if a.table != b.table {
		return a.table == rtTableMain
	}

	return a.priority < b.priority
}
