// Copyright 2026
// license that can be found in the LICENSE file.

//go:build linux

package route

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/netip"
	"syscall"

	"github.com/name212/netpacket/host/iface"
	"github.com/name212/netpacket/host/internal/netlink"
)

const (
	sizeofRtMsg = syscall.SizeofRtMsg
	sizeofRtNexthop = 8 // struct rtnexthop: rtnh_len (2), rtnh_flags (1), rtnh_hops (1), rtnh_ifindex (4)

	rtnhFDead     = 0x1
	rtnhFLinkdown = 0x10
	rtnhDeadMask  = rtnhFDead | rtnhFLinkdown
)

type linuxRouteProvider struct{}

func newOSRouteProvider() (routeProvider, error) {
	return &linuxRouteProvider{}, nil
}

func (p *linuxRouteProvider) defaultIfIndex(ctx context.Context, isV6 bool, isIfaceUp func(ifIndex int) bool) (int, error) {
	return DefaultRouteIfIndex(ctx, isV6, isIfaceUp)
}

func (p *linuxRouteProvider) add(ctx context.Context, r Route, replace bool) error {
	nl, err := netlink.OpenRouteSocket()
	if err != nil {
		return err
	}
	defer func() {
		_ = nl.Close()
	}()

	ifIdx, err := resolveOutIfIndex(ctx, nl, r)
	if err != nil {
		return err
	}

	payload := buildRtMsgPayload(r, ifIdx, true)

	flags := uint16(syscall.NLM_F_CREATE | syscall.NLM_F_EXCL)
	if replace {
		flags = syscall.NLM_F_CREATE | syscall.NLM_F_REPLACE
	}

	if err := nl.Request(ctx, syscall.RTM_NEWROUTE, flags, payload); err != nil {
		return fmt.Errorf("netlink RTM_NEWROUTE %s: %w", r.Dst, err)
	}

	return nil
}

func (p *linuxRouteProvider) del(ctx context.Context, r Route) error {
	nl, err := netlink.OpenRouteSocket()
	if err != nil {
		return err
	}
	defer func() {
		_ = nl.Close()
	}()

	ifIdx, err := resolveOutIfIndex(ctx, nl, r)
	if err != nil {
		return err
	}

	payload := buildRtMsgPayload(r, ifIdx, false)

	if err := nl.Request(ctx, syscall.RTM_DELROUTE, 0, payload); err != nil {
		if errors.Is(err, syscall.ESRCH) || errors.Is(err, syscall.ENOENT) {
			return nil
		}
		return fmt.Errorf("netlink RTM_DELROUTE %s: %w", r.Dst, err)
	}

	return nil
}

func (p *linuxRouteProvider) exists(ctx context.Context, r Route) (bool, error) {
	nl, err := netlink.OpenRouteSocket()
	if err != nil {
		return false, err
	}
	defer func() {
		_ = nl.Close()
	}()

	ifIdx, err := resolveOutIfIndex(ctx, nl, r)
	if err != nil {
		return false, err
	}

	family := uint8(syscall.AF_INET)
	if r.Dst.Addr().Is6() {
		family = syscall.AF_INET6
	}

	msgs, err := nl.Dump(ctx, syscall.RTM_GETROUTE, family)
	if err != nil {
		return false, fmt.Errorf("dump routes: %w", err)
	}

	targetMasked := r.Dst.Masked()
	targetTable := uint32(netlink.RtTableMain)
	if r.Table > 0 {
		targetTable = uint32(r.Table)
	}

	for _, m := range msgs {
		if m.Header.Type != syscall.RTM_NEWROUTE {
			continue
		}

		matched, err := matchRouteMsg(m.Data, family, targetMasked, targetTable, r.Gw, ifIdx)
		if err != nil {
			return false, err
		}
		if matched {
			return true, nil
		}
	}

	return false, nil
}

func resolveOutIfIndex(ctx context.Context, nl *netlink.Socket, r Route) (int, error) {
	if r.OutIfaceIndex > 0 {
		return r.OutIfaceIndex, nil
	}

	if r.OutIface == "" {
		return 0, nil
	}

	msg, err := nl.GetLinkByName(ctx, r.OutIface)
	if err != nil {
		return 0, fmt.Errorf("resolve output interface '%s': %w", r.OutIface, err)
	}

	if len(msg.Data) < syscall.SizeofIfInfomsg {
		return 0, fmt.Errorf("short ifinfomsg for '%s'", r.OutIface)
	}

	return int(int32(netlink.NativeEndian.Uint32(msg.Data[4:8]))), nil
}

func buildRtMsgPayload(r Route, ifIdx int, forCreate bool) []byte {
	masked := r.Dst.Masked()
	addr := masked.Addr().Unmap()

	family := uint8(syscall.AF_INET)
	if addr.Is6() {
		family = syscall.AF_INET6
	}

	table := uint32(netlink.RtTableMain)
	if r.Table > 0 {
		table = uint32(r.Table)
	}

	buf := make([]byte, sizeofRtMsg)
	buf[0] = family
	buf[1] = uint8(masked.Bits())
	if table <= 255 {
		buf[4] = uint8(table)
	} else {
		buf[4] = syscall.RT_TABLE_UNSPEC
	}

	if forCreate {
		buf[5] = syscall.RTPROT_STATIC
		buf[6] = syscall.RT_SCOPE_UNIVERSE
		if !r.Gw.IsValid() {
			buf[6] = syscall.RT_SCOPE_LINK
		}
		buf[7] = syscall.RTN_UNICAST
	}

	if masked.Bits() > 0 {
		buf = netlink.AppendRtAttr(buf, syscall.RTA_DST, addr.AsSlice())
	}

	if r.Gw.IsValid() {
		buf = netlink.AppendRtAttr(buf, syscall.RTA_GATEWAY, r.Gw.Unmap().AsSlice())
	}

	if r.Src.IsValid() {
		buf = netlink.AppendRtAttr(buf, syscall.RTA_PREFSRC, r.Src.Unmap().AsSlice())
	}

	if ifIdx > 0 {
		buf = netlink.AppendRtAttrUint32(buf, syscall.RTA_OIF, uint32(ifIdx))
	}

	if r.Priority > 0 {
		buf = netlink.AppendRtAttrUint32(buf, syscall.RTA_PRIORITY, uint32(r.Priority))
	}

	if table > 255 {
		buf = netlink.AppendRtAttrUint32(buf, netlink.RtaTable, table)
	}

	return buf
}

func matchRouteMsg(data []byte, expectedFamily uint8, targetDst netip.Prefix, targetTable uint32, targetGw netip.Addr, targetIfIdx int) (bool, error) {
	if len(data) < sizeofRtMsg {
		return false, fmt.Errorf("short rtmsg: %d < %d", len(data), sizeofRtMsg)
	}

	family := data[0]
	dstLen := int(data[1])
	table := uint32(data[4])
	routeType := data[7]
	flags := netlink.NativeEndian.Uint32(data[8:12])

	if family != expectedFamily || routeType != syscall.RTN_UNICAST || flags&syscall.RTM_F_CLONED != 0 {
		return false, nil
	}

	if dstLen != targetDst.Bits() {
		return false, nil
	}

	attrs, err := netlink.ParseRtAttrs(data[sizeofRtMsg:])
	if err != nil {
		return false, err
	}

	var dstAddr, gwAddr netip.Addr
	var oif int

	for _, attr := range attrs {
		switch attr.Type {
		case syscall.RTA_DST:
			if a, ok := netip.AddrFromSlice(attr.Data); ok {
				dstAddr = a.Unmap()
			}
		case syscall.RTA_GATEWAY:
			if a, ok := netip.AddrFromSlice(attr.Data); ok {
				gwAddr = a.Unmap()
			}
		case syscall.RTA_OIF:
			if len(attr.Data) >= 4 {
				oif = int(int32(netlink.NativeEndian.Uint32(attr.Data[:4])))
			}
		case netlink.RtaTable:
			if len(attr.Data) >= 4 {
				table = netlink.NativeEndian.Uint32(attr.Data[:4])
			}
		}
	}

	if table != targetTable {
		return false, nil
	}

	if dstLen > 0 {
		if !dstAddr.IsValid() || netip.PrefixFrom(dstAddr, dstLen).Masked() != targetDst {
			return false, nil
		}
	}

	if targetGw.IsValid() && gwAddr != targetGw.Unmap() {
		return false, nil
	}

	if targetIfIdx > 0 && oif != targetIfIdx {
		return false, nil
	}

	return true, nil
}

func findDefaultInterfaceIndices(ctx context.Context, byIndex map[int]*iface.NetInterface) (int, int, error) {
	isUp := func(ifIndex int) bool {
		return isInterfaceUpByIndex(ifIndex, byIndex)
	}

	v4Idx, err := DefaultRouteIfIndex(ctx, false, isUp)
	if err != nil {
		return 0, 0, fmt.Errorf("detect ipv4 default route: %w", err)
	}

	v6Idx, err := DefaultRouteIfIndex(ctx, true, isUp)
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

type defaultRouteCandidate struct {
	ifIndex  int
	priority uint32
	table    uint32
}

func findDefaultRouteIfIndex(ctx context.Context, nl *netlink.Socket, family uint8, byIndex map[int]*iface.NetInterface) (int, error) {
	msgs, err := nl.Dump(ctx, syscall.RTM_GETROUTE, family)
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

func parseDefaultRouteCandidate(data []byte, expectedFamily uint8, byIndex map[int]*iface.NetInterface) (defaultRouteCandidate, bool, error) {
	if len(data) < sizeofRtMsg {
		return defaultRouteCandidate{}, false, fmt.Errorf("short rtmsg: %d < %d", len(data), sizeofRtMsg)
	}

	family := data[0]
	dstLen := data[1]
	table := uint32(data[4])
	routeType := data[7]
	flags := netlink.NativeEndian.Uint32(data[8:12])

	if family != expectedFamily {
		return defaultRouteCandidate{}, false, nil
	}

	// Default route has destination prefix length 0 and unicast route type.
	if dstLen != 0 || routeType != syscall.RTN_UNICAST {
		return defaultRouteCandidate{}, false, nil
	}

	// Skip cloned/cached routes or routes marked dead/linkdown.
	if flags&syscall.RTM_F_CLONED != 0 || flags&netlink.RtnhDeadMask != 0 {
		return defaultRouteCandidate{}, false, nil
	}

	attrs, err := netlink.ParseRtAttrs(data[sizeofRtMsg:])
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
		switch attr.Type {
		case syscall.RTA_DST:
			hasDst = true
		case syscall.RTA_OIF:
			if len(attr.Data) >= 4 {
				cand.ifIndex = int(int32(netlink.NativeEndian.Uint32(attr.Data[:4])))
			}
		case syscall.RTA_MULTIPATH:
			multipathData = attr.Data
		case syscall.RTA_PRIORITY:
			if len(attr.Data) >= 4 {
				cand.priority = netlink.NativeEndian.Uint32(attr.Data[:4])
			}
		case netlink.RtaTable:
			if len(attr.Data) >= 4 {
				cand.table = netlink.NativeEndian.Uint32(attr.Data[:4])
			}
		}
	}

	if hasDst {
		return defaultRouteCandidate{}, false, nil
	}

	// Restrict to the main routing table unless no main route exists.
	if cand.table != netlink.RtTableMain && cand.table != syscall.RT_TABLE_DEFAULT {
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

const (

)

func selectMultipathIfIndex(b []byte, byIndex map[int]*iface.NetInterface) (int, bool, error) {
	for len(b) >= sizeofRtNexthop {
		nhLen := int(netlink.NativeEndian.Uint16(b[0:2]))
		nhFlags := b[2]
		nhIfIndex := int(int32(netlink.NativeEndian.Uint32(b[4:8])))

		if nhLen < sizeofRtNexthop || nhLen > len(b) {
			return 0, false, fmt.Errorf("invalid rtnexthop length %d (remaining %d)", nhLen, len(b))
		}

		if nhFlags&rtnhDeadMask == 0 && isInterfaceUpByIndex(nhIfIndex, byIndex) {
			return nhIfIndex, true, nil
		}

		aligned := netlink.RtaAlignOf(nhLen)
		if aligned >= len(b) {
			break
		}
		b = b[aligned:]
	}

	return 0, false, nil
}

func isBetterDefaultRoute(a, b defaultRouteCandidate) bool {
	if a.table != b.table {
		return a.table == netlink.RtTableMain
	}

	return a.priority < b.priority
}
