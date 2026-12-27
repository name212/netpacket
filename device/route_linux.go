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

const (
	sizeofRtMsg     = syscall.SizeofRtMsg
	sizeofRtNexthop = 8 // struct rtnexthop: rtnh_len (2), rtnh_flags (1), rtnh_hops (1), rtnh_ifindex (4)

	rtnhFDead     = 0x1
	rtnhFLinkdown = 0x10
	rtnhDeadMask  = rtnhFDead | rtnhFLinkdown
)

type defaultRouteCandidate struct {
	ifIndex  int
	priority uint32
	table    uint32
}

// findDefaultInterfaceIndices returns the active output interface indices for IPv4 and IPv6 default routes.
// Routes pointing to interfaces that are not [NetInterfaceStateUp] or flagged as dead/linkdown are ignored.
// A returned index <= 0 indicates that no active default route exists for that address family.
func findDefaultInterfaceIndices(ctx context.Context, nl *netlinkSocket, byIndex map[int]*NetInterface) (int, int, error) {
	v4Idx, err := findDefaultRouteIfIndex(ctx, nl, syscall.AF_INET, byIndex)
	if err != nil {
		return 0, 0, fmt.Errorf("detect ipv4 default route: %w", err)
	}

	v6Idx, err := findDefaultRouteIfIndex(ctx, nl, syscall.AF_INET6, byIndex)
	if err != nil {
		return 0, 0, fmt.Errorf("detect ipv6 default route: %w", err)
	}

	return v4Idx, v6Idx, nil
}

func findDefaultRouteIfIndex(ctx context.Context, nl *netlinkSocket, family uint8, byIndex map[int]*NetInterface) (int, error) {
	msgs, err := nl.dump(ctx, syscall.RTM_GETROUTE, family)
	if err != nil {
		return 0, err
	}

	var best *defaultRouteCandidate

	for _, m := range msgs {
		if m.Header.Type != syscall.RTM_NEWROUTE {
			continue
		}

		cand, ok, err := parseDefaultRouteCandidate(m.Data, family, byIndex)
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

func parseDefaultRouteCandidate(data []byte, expectedFamily uint8, byIndex map[int]*NetInterface) (defaultRouteCandidate, bool, error) {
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

	// Skip cloned/cached routes or routes marked dead/linkdown.
	if flags&syscall.RTM_F_CLONED != 0 || flags&rtnhDeadMask != 0 {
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
	var multipathData []byte

	for _, attr := range attrs {
		switch attr.typ {
		case syscall.RTA_DST:
			hasDst = true
		case syscall.RTA_OIF:
			if len(attr.data) >= 4 {
				cand.ifIndex = int(int32(nativeEndian.Uint32(attr.data[:4])))
			}
		case syscall.RTA_MULTIPATH:
			multipathData = attr.data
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

	if hasDst {
		return defaultRouteCandidate{}, false, nil
	}

	// Restrict to the main routing table unless no main route exists.
	if cand.table != rtTableMain && cand.table != syscall.RT_TABLE_DEFAULT {
		return defaultRouteCandidate{}, false, nil
	}

	if len(multipathData) > 0 {
		mpIfIndex, ok, err := selectMultipathIfIndex(multipathData, byIndex)
		if err != nil {
			return defaultRouteCandidate{}, false, err
		}
		if !ok {
			return defaultRouteCandidate{}, false, nil
		}
		cand.ifIndex = mpIfIndex
	}

	if !isInterfaceUpByIndex(cand.ifIndex, byIndex) {
		return defaultRouteCandidate{}, false, nil
	}

	return cand, true, nil
}

func selectMultipathIfIndex(b []byte, byIndex map[int]*NetInterface) (int, bool, error) {
	for len(b) >= sizeofRtNexthop {
		nhLen := int(nativeEndian.Uint16(b[0:2]))
		nhFlags := b[2]
		nhIfIndex := int(int32(nativeEndian.Uint32(b[4:8])))

		if nhLen < sizeofRtNexthop || nhLen > len(b) {
			return 0, false, fmt.Errorf("invalid rtnexthop length %d (remaining %d)", nhLen, len(b))
		}

		if nhFlags&rtnhDeadMask == 0 && isInterfaceUpByIndex(nhIfIndex, byIndex) {
			return nhIfIndex, true, nil
		}

		aligned := rtaAlignOf(nhLen)
		if aligned >= len(b) {
			break
		}
		b = b[aligned:]
	}

	return 0, false, nil
}

func isInterfaceUpByIndex(ifIndex int, byIndex map[int]*NetInterface) bool {
	if ifIndex <= 0 {
		return false
	}

	iface, ok := byIndex[ifIndex]
	return ok && iface != nil && iface.IsUp()
}

func isBetterDefaultRoute(a, b defaultRouteCandidate) bool {
	if a.table != b.table {
		return a.table == rtTableMain
	}

	return a.priority < b.priority
}
