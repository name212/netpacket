// Copyright 2026
// license that can be found in the LICENSE file.

//go:build linux

package host

import (
	"context"
	"fmt"
	"net/netip"
	"syscall"

	"github.com/name212/netpacket/host/iface"
	"github.com/name212/netpacket/host/internal/netlink"
)

const (
	sizeofIfInfoMsg = syscall.SizeofIfInfomsg
	sizeofIfAddrMsg = syscall.SizeofIfAddrmsg
)

type linuxProvider struct{}

func newOSProvider() (provider, error) {
	return &linuxProvider{}, nil
}

func (p *linuxProvider) interfaces(ctx context.Context) ([]*iface.NetInterface, error) {
	nl, err := netlink.OpenRouteSocket()
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = nl.Close()
	}()

	linkMsgs, err := nl.Dump(ctx, syscall.RTM_GETLINK, syscall.AF_UNSPEC)
	if err != nil {
		return nil, fmt.Errorf("dump network links: %w", err)
	}

	ordered := make([]*iface.NetInterface, 0, len(linkMsgs))
	byIndex := make(map[int]*iface.NetInterface, len(linkMsgs))

	for _, m := range linkMsgs {
		if m.Header.Type != syscall.RTM_NEWLINK {
			continue
		}

		idx, iface, err := parseLinkMessage(m.Data)
		if err != nil {
			return nil, fmt.Errorf("parse link message: %w", err)
		}

		ordered = append(ordered, iface)
		byIndex[idx] = iface
	}

	if err := p.populateAddresses(ctx, nl, byIndex); err != nil {
		return nil, err
	}

	v4DefIdx, v6DefIdx, err := findDefaultInterfaceIndices(ctx, byIndex)
	if err != nil {
		return nil, err
	}

	if v4DefIdx > 0 {
		if iface, ok := byIndex[v4DefIdx]; ok {
			iface.IsDefaultV4 = true
			iface.IsDefault = true
		}
	}

	if v6DefIdx > 0 {
		if iface, ok := byIndex[v6DefIdx]; ok {
			iface.IsDefaultV6 = true
			iface.IsDefault = true
		}
	}

	return ordered, nil
}

func (p *linuxProvider) populateAddresses(ctx context.Context, nl *netlink.Socket, byIndex map[int]*iface.NetInterface) error {
	addrMsgs, err := nl.Dump(ctx, syscall.RTM_GETADDR, syscall.AF_UNSPEC)
	if err != nil {
		return fmt.Errorf("dump network addresses: %w", err)
	}

	for _, m := range addrMsgs {
		if m.Header.Type != syscall.RTM_NEWADDR {
			continue
		}

		idx, prefix, isV6, ok, err := parseAddrMessage(m.Data)
		if err != nil {
			return fmt.Errorf("parse address message: %w", err)
		}
		if !ok {
			continue
		}

		iface, exists := byIndex[idx]
		if !exists {
			continue
		}

		if isV6 {
			if !iface.V6Addr.IsValid() {
				iface.V6Addr = prefix
			} else {
				iface.AdditionalV6Addreses = append(iface.AdditionalV6Addreses, prefix)
			}
		} else {
			if !iface.V4Addr.IsValid() {
				iface.V4Addr = prefix
			} else {
				iface.AdditionalV4Addreses = append(iface.AdditionalV4Addreses, prefix)
			}
		}
	}

	return nil
}

func parseLinkMessage(data []byte) (int, *iface.NetInterface, error) {
	if len(data) < sizeofIfInfoMsg {
		return 0, nil, fmt.Errorf("short ifinfomsg: %d < %d", len(data), sizeofIfInfoMsg)
	}

	ifIndex := int(int32(netlink.NativeEndian.Uint32(data[4:8])))
	flags := netlink.NativeEndian.Uint32(data[8:12])

	attrs, err := netlink.ParseRtAttrs(data[sizeofIfInfoMsg:])
	if err != nil {
		return 0, nil, err
	}

	iface := &iface.NetInterface{
		IsLoopback: flags&syscall.IFF_LOOPBACK != 0,
	}

	operState := uint8(netlink.IfOperUnknown)
	hasOperState := false

	for _, attr := range attrs {
		switch attr.Type {
		case syscall.IFLA_IFNAME:
			iface.Name = netlink.ParseCString(attr.Data)
		case syscall.IFLA_MTU:
			if len(attr.Data) >= 4 {
				iface.MTU = int(netlink.NativeEndian.Uint32(attr.Data[:4]))
			}
		case netlink.IflaOperState:
			if len(attr.Data) >= 1 {
				operState = attr.Data[0]
				hasOperState = true
			}
		case netlink.IflaPropList:
			aliases, err := parseAltNames(attr.Data)
			if err != nil {
				return 0, nil, err
			}
			for _, alias := range aliases {
				addAlias(iface, alias)
			}
		}
	}

	iface.State = resolveInterfaceState(flags, operState, hasOperState)

	return ifIndex, iface, nil
}

func parseAltNames(data []byte) ([]string, error) {
	nested, err := netlink.ParseRtAttrs(data)
	if err != nil {
		return nil, err
	}

	var aliases []string
	for _, attr := range nested {
		typ := attr.Type & 0x3FFF
		if typ == netlink.IflaAltIfname {
			name := netlink.ParseCString(attr.Data)
			if name != "" {
				aliases = append(aliases, name)
			}
		}
	}

	return aliases, nil
}

func addAlias(iface *iface.NetInterface, alias string) {
	if alias == "" || alias == iface.Name {
		return
	}

	if iface.NameAliasesMap == nil {
		iface.NameAliasesMap = make(map[string]struct{})
	}

	if _, exists := iface.NameAliasesMap[alias]; exists {
		return
	}

	iface.NameAliasesMap[alias] = struct{}{}
	iface.NameAliases = append(iface.NameAliases, alias)
}

func resolveInterfaceState(flags uint32, operState uint8, hasOperState bool) iface.NetInterfaceState {
	adminUp := flags&syscall.IFF_UP != 0
	if !adminUp {
		return iface.NetInterfaceStateDown
	}

	if !hasOperState {
		return iface.NetInterfaceStateUp
	}

	switch operState {
	case netlink.IfOperUp, netlink.IfOperUnknown:
		return iface.NetInterfaceStateUp
	case netlink.IfOperDown, netlink.IfOperLowerDown:
		return iface.NetInterfaceStateDown
	default:
		return iface.NetInterfaceStateUnknown
	}
}

func parseAddrMessage(data []byte) (int, netip.Prefix, bool, bool, error) {
	if len(data) < sizeofIfAddrMsg {
		return 0, netip.Prefix{}, false, false, fmt.Errorf("short ifaddrmsg: %d < %d", len(data), sizeofIfAddrMsg)
	}

	family := data[0]
	prefixLen := int(data[1])
	ifIndex := int(netlink.NativeEndian.Uint32(data[4:8]))

	if family != syscall.AF_INET && family != syscall.AF_INET6 {
		return 0, netip.Prefix{}, false, false, nil
	}

	attrs, err := netlink.ParseRtAttrs(data[sizeofIfAddrMsg:])
	if err != nil {
		return 0, netip.Prefix{}, false, false, err
	}

	var localBytes, addrBytes []byte
	for _, attr := range attrs {
		switch attr.Type {
		case syscall.IFA_LOCAL:
			localBytes = attr.Data
		case syscall.IFA_ADDRESS:
			addrBytes = attr.Data
		}
	}

	raw := localBytes
	if len(raw) == 0 {
		raw = addrBytes
	}

	addr, ok := netip.AddrFromSlice(raw)
	if !ok {
		return 0, netip.Prefix{}, false, false, nil
	}

	addr = addr.Unmap()
	prefix := netip.PrefixFrom(addr, prefixLen)
	if !prefix.IsValid() {
		return 0, netip.Prefix{}, false, false, nil
	}

	return ifIndex, prefix, family == syscall.AF_INET6, true, nil
}

func (p *linuxProvider) interfaceByName(ctx context.Context, name string) (*iface.NetInterface, error) {
	nl, err := netlink.OpenRouteSocket()
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = nl.Close()
	}()

	msg, err := nl.GetLinkByName(ctx, name)
	if err != nil {
		return nil, err
	}

	idx, ifaceObj, err := parseLinkMessage(msg.Data)
	if err != nil {
		return nil, fmt.Errorf("parse link message: %w", err)
	}

	byIndex := map[int]*iface.NetInterface{
		idx: ifaceObj,
	}

	if err := p.populateAddresses(ctx, nl, byIndex); err != nil {
		return nil, err
	}

	v4DefIdx, v6DefIdx, err := findDefaultInterfaceIndices(ctx, byIndex)
	if err != nil {
		return nil, err
	}

	if v4DefIdx == idx {
		ifaceObj.IsDefaultV4 = true
		ifaceObj.IsDefault = true
	}

	if v6DefIdx == idx {
		ifaceObj.IsDefaultV6 = true
		ifaceObj.IsDefault = true
	}

	return ifaceObj, nil
}
