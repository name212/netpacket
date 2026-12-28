// Copyright 2026
// license that can be found in the LICENSE file.

//go:build linux

package host

import (
	"context"
	"fmt"
	"net/netip"
	"syscall"
)

const (
	sizeofIfInfoMsg = syscall.SizeofIfInfomsg
	sizeofIfAddrMsg = syscall.SizeofIfAddrmsg
)

type linuxProvider struct{}

func newOSProvider() (provider, error) {
	return &linuxProvider{}, nil
}

func (p *linuxProvider) interfaces(ctx context.Context) ([]*NetInterface, error) {
	nl, err := openNetlinkRouteSocket()
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = nl.close()
	}()

	linkMsgs, err := nl.dump(ctx, syscall.RTM_GETLINK, syscall.AF_UNSPEC)
	if err != nil {
		return nil, fmt.Errorf("dump network links: %w", err)
	}

	ordered := make([]*NetInterface, 0, len(linkMsgs))
	byIndex := make(map[int]*NetInterface, len(linkMsgs))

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

	v4DefIdx, v6DefIdx, err := findDefaultInterfaceIndices(ctx, nl, byIndex)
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

func (p *linuxProvider) populateAddresses(ctx context.Context, nl *netlinkSocket, byIndex map[int]*NetInterface) error {
	addrMsgs, err := nl.dump(ctx, syscall.RTM_GETADDR, syscall.AF_UNSPEC)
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

func parseLinkMessage(data []byte) (int, *NetInterface, error) {
	if len(data) < sizeofIfInfoMsg {
		return 0, nil, fmt.Errorf("short ifinfomsg: %d < %d", len(data), sizeofIfInfoMsg)
	}

	ifIndex := int(int32(nativeEndian.Uint32(data[4:8])))
	flags := nativeEndian.Uint32(data[8:12])

	attrs, err := parseRtAttrs(data[sizeofIfInfoMsg:])
	if err != nil {
		return 0, nil, err
	}

	iface := &NetInterface{
		IsLoopback: flags&syscall.IFF_LOOPBACK != 0,
	}

	operState := uint8(ifOperUnknown)
	hasOperState := false

	for _, attr := range attrs {
		switch attr.typ {
		case syscall.IFLA_IFNAME:
			iface.Name = parseCString(attr.data)
		case syscall.IFLA_MTU:
			if len(attr.data) >= 4 {
				iface.MTU = int(nativeEndian.Uint32(attr.data[:4]))
			}
		case iflaOperState:
			if len(attr.data) >= 1 {
				operState = attr.data[0]
				hasOperState = true
			}
		case iflaPropList:
			aliases, err := parseAltNames(attr.data)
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
	nested, err := parseRtAttrs(data)
	if err != nil {
		return nil, err
	}

	var aliases []string
	for _, attr := range nested {
		// Mask NLA_F_NESTED (0x8000) if present.
		typ := attr.typ & 0x3FFF
		if typ == iflaAltIfname {
			name := parseCString(attr.data)
			if name != "" {
				aliases = append(aliases, name)
			}
		}
	}

	return aliases, nil
}

func addAlias(iface *NetInterface, alias string) {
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

func resolveInterfaceState(flags uint32, operState uint8, hasOperState bool) NetInterfaceState {
	adminUp := flags&syscall.IFF_UP != 0
	if !adminUp {
		return NetInterfaceStateDown
	}

	if !hasOperState {
		return NetInterfaceStateUp
	}

	switch operState {
	case ifOperUp, ifOperUnknown:
		return NetInterfaceStateUp
	case ifOperDown, ifOperLowerDown:
		return NetInterfaceStateDown
	default:
		return NetInterfaceStateUnknown
	}
}

func parseAddrMessage(data []byte) (int, netip.Prefix, bool, bool, error) {
	if len(data) < sizeofIfAddrMsg {
		return 0, netip.Prefix{}, false, false, fmt.Errorf("short ifaddrmsg: %d < %d", len(data), sizeofIfAddrMsg)
	}

	family := data[0]
	prefixLen := int(data[1])
	ifIndex := int(nativeEndian.Uint32(data[4:8]))

	if family != syscall.AF_INET && family != syscall.AF_INET6 {
		return 0, netip.Prefix{}, false, false, nil
	}

	attrs, err := parseRtAttrs(data[sizeofIfAddrMsg:])
	if err != nil {
		return 0, netip.Prefix{}, false, false, err
	}

	var localBytes, addrBytes []byte
	for _, attr := range attrs {
		switch attr.typ {
		case syscall.IFA_LOCAL:
			localBytes = attr.data
		case syscall.IFA_ADDRESS:
			addrBytes = attr.data
		}
	}

	// Prefer IFA_LOCAL over IFA_ADDRESS for point-to-point interfaces (e.g. WireGuard/TUN).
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

func (p *linuxProvider) interfaceByName(ctx context.Context, name string) (*NetInterface, error) {
	nl, err := openNetlinkRouteSocket()
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = nl.close()
	}()

	msg, err := nl.getLinkByName(ctx, name)
	if err != nil {
		return nil, err
	}

	idx, iface, err := parseLinkMessage(msg.Data)
	if err != nil {
		return nil, fmt.Errorf("parse link message: %w", err)
	}

	byIndex := map[int]*NetInterface{
		idx: iface,
	}

	if err := p.populateAddresses(ctx, nl, byIndex); err != nil {
		return nil, err
	}

	v4DefIdx, v6DefIdx, err := findDefaultInterfaceIndices(ctx, nl, byIndex)
	if err != nil {
		return nil, err
	}

	if v4DefIdx == idx {
		iface.IsDefaultV4 = true
		iface.IsDefault = true
	}

	if v6DefIdx == idx {
		iface.IsDefaultV6 = true
		iface.IsDefault = true
	}

	return iface, nil
}
