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

	"github.com/name212/netpacket/host/internal/netlink"
)

const (
	sizeofRtMsg     = syscall.SizeofRtMsg
	sizeofRtNexthop = 8 // struct rtnexthop: rtnh_len (2), rtnh_flags (1), rtnh_hops (1), rtnh_ifindex (4)
)

type linuxRouteProvider struct{}

func newOSRouteProvider() (routeProvider, error) {
	return &linuxRouteProvider{}, nil
}

func (p *linuxRouteProvider) defaultIfIndex(ctx context.Context, isV6 bool, isIfaceUp func(ifIndex int) bool) (int, error) {
	nl, err := netlink.OpenRouteSocket()
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = nl.Close()
	}()

	family := uint8(syscall.AF_INET)
	if isV6 {
		family = syscall.AF_INET6
	}

	return findDefaultRouteIfIndex(ctx, nl, family, isIfaceUp)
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

type defaultRouteCandidate struct {
	ifIndex  int
	priority uint32
	table    uint32
}

func findDefaultRouteIfIndex(ctx context.Context, nl *netlink.Socket, family uint8, isIfaceUp func(ifIndex int) bool) (int, error) {
	msgs, err := nl.Dump(ctx, syscall.RTM_GETROUTE, family)
	if err != nil {
		return 0, err
	}

	var best *defaultRouteCandidate

	for _, m := range msgs {
		if m.Header.Type != syscall.RTM_NEWROUTE {
			continue
		}

		cand, ok, err := parseDefaultRouteCandidate(m.Data, family, isIfaceUp)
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

func parseDefaultRouteCandidate(data []byte, expectedFamily uint8, isIfaceUp func(ifIndex int) bool) (defaultRouteCandidate, bool, error) {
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

	if dstLen != 0 || routeType != syscall.RTN_UNICAST {
		return defaultRouteCandidate{}, false, nil
	}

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

	if cand.table != netlink.RtTableMain && cand.table != syscall.RT_TABLE_DEFAULT {
		return defaultRouteCandidate{}, false, nil
	}

	if len(multipathData) > 0 {
		mpIfIndex, ok, err := selectMultipathIfIndex(multipathData, isIfaceUp)
		if err != nil {
			return defaultRouteCandidate{}, false, err
		}
		if !ok {
			return defaultRouteCandidate{}, false, nil
		}
		cand.ifIndex = mpIfIndex
	}

	if !checkIfaceUp(cand.ifIndex, isIfaceUp) {
		return defaultRouteCandidate{}, false, nil
	}

	return cand, true, nil
}

func selectMultipathIfIndex(b []byte, isIfaceUp func(ifIndex int) bool) (int, bool, error) {
	for len(b) >= sizeofRtNexthop {
		nhLen := int(netlink.NativeEndian.Uint16(b[0:2]))
		nhFlags := b[2]
		nhIfIndex := int(int32(netlink.NativeEndian.Uint32(b[4:8])))

		if nhLen < sizeofRtNexthop || nhLen > len(b) {
			return 0, false, fmt.Errorf("invalid rtnexthop length %d (remaining %d)", nhLen, len(b))
		}

		if nhFlags&netlink.RtnhDeadMask == 0 && checkIfaceUp(nhIfIndex, isIfaceUp) {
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

func checkIfaceUp(ifIndex int, isIfaceUp func(ifIndex int) bool) bool {
	if ifIndex <= 0 {
		return false
	}
	if isIfaceUp == nil {
		return true
	}
	return isIfaceUp(ifIndex)
}
