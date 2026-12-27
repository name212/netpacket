// Copyright 2026
// license that can be found in the LICENSE file.

package device

import (
	"net/netip"
	"slices"
)

// NetInterface describes a network interface and its IPv4/IPv6 network configuration in the system.
type NetInterface struct {
	// Name is the primary system name of the network interface (for example, "eth0" or "lo").
	Name string
	// NameAliases holds alternative interface names (such as Linux altname properties), if any.
	NameAliases []string
	// NameAliasesMap provides O(1) lookup for alternative interface names.
	NameAliasesMap map[string]struct{}
	// State is the operational state of the interface.
	State NetInterfaceState
	// V4Addr is the primary (first) IPv4 address and prefix assigned to the interface.
	V4Addr netip.Prefix
	// V6Addr is the primary (first) IPv6 address and prefix assigned to the interface.
	V6Addr netip.Prefix
	// AdditionalV4Addreses holds secondary IPv4 prefixes assigned to the interface, or nil if none.
	AdditionalV4Addreses []netip.Prefix
	// AdditionalV6Addreses holds secondary IPv6 prefixes assigned to the interface, or nil if none.
	AdditionalV6Addreses []netip.Prefix
	// MTU is the Maximum Transmission Unit of the interface in bytes, if available.
	MTU int
	// IsLoopback reports whether the interface is a loopback device.
	IsLoopback bool
	// IsDefault reports whether the interface carries any system default route (IPv4 or IPv6).
	IsDefault bool
	// IsDefaultV4 reports whether the interface carries the active IPv4 default route.
	IsDefaultV4 bool
	// IsDefaultV6 reports whether the interface carries the active IPv6 default route.
	IsDefaultV6 bool
}

// AsName reports whether name matches the primary interface name or any of its aliases.
func (n *NetInterface) AsName(name string) bool {
	if n == nil || name == "" {
		return false
	}

	if n.Name == name {
		return true
	}

	if len(n.NameAliasesMap) > 0 {
		if _, ok := n.NameAliasesMap[name]; ok {
			return true
		}
	}

	return slices.Contains(n.NameAliases, name)
}

// IsUp reports whether the interface state is [NetInterfaceStateUp].
func (n *NetInterface) IsUp() bool {
	return n != nil && n.State == NetInterfaceStateUp
}

// IsDown reports whether the interface state is [NetInterfaceStateDown].
func (n *NetInterface) IsDown() bool {
	return n != nil && n.State == NetInterfaceStateDown
}

// AsV4 reports whether the interface is up and has addr assigned as its primary or secondary IPv4 address.
// It returns false if addr is invalid or not an IPv4 address.
func (n *NetInterface) AsV4(addr netip.Addr) bool {
	if !n.IsUp() || !addr.IsValid() || !addr.Is4() {
		return false
	}

	if n.V4Addr.IsValid() && n.V4Addr.Addr() == addr {
		return true
	}

	for _, p := range n.AdditionalV4Addreses {
		if p.IsValid() && p.Addr() == addr {
			return true
		}
	}

	return false
}

// AsV6 reports whether the interface is up and has addr assigned as its primary or secondary IPv6 address.
// It returns false if addr is invalid or not an IPv6 address.
func (n *NetInterface) AsV6(addr netip.Addr) bool {
	if !n.IsUp() || !addr.IsValid() || !addr.Is6() {
		return false
	}

	if n.V6Addr.IsValid() && n.V6Addr.Addr() == addr {
		return true
	}

	for _, p := range n.AdditionalV6Addreses {
		if p.IsValid() && p.Addr() == addr {
			return true
		}
	}

	return false
}

// CanRoutedStrict reports whether addr falls within any subnet prefix assigned to the interface
// for the corresponding address family (IPv4 or IPv6).
func (n *NetInterface) CanRoutedStrict(addr netip.Addr) bool {
	if n == nil || !addr.IsValid() {
		return false
	}

	if addr.Is4() {
		return prefixContains(n.V4Addr, addr) || anyPrefixContains(n.AdditionalV4Addreses, addr)
	}

	if addr.Is6() {
		return prefixContains(n.V6Addr, addr) || anyPrefixContains(n.AdditionalV6Addreses, addr)
	}

	return false
}

// CanRouted reports whether addr can be routed via this interface.
// For IPv4 addresses it returns true if [NetInterface.IsDefaultV4] is set; for IPv6 addresses
// it returns true if [NetInterface.IsDefaultV6] is set. Otherwise it falls back to [NetInterface.CanRoutedStrict].
func (n *NetInterface) CanRouted(addr netip.Addr) bool {
	if n == nil || !addr.IsValid() {
		return false
	}

	legacyDefault := n.IsDefault && !n.IsDefaultV4 && !n.IsDefaultV6

	if addr.Is4() && (n.IsDefaultV4 || legacyDefault) {
		return true
	}

	if addr.Is6() && (n.IsDefaultV6 || legacyDefault) {
		return true
	}

	return n.CanRoutedStrict(addr)
}

func prefixContains(p netip.Prefix, addr netip.Addr) bool {
	return p.IsValid() && p.Contains(addr)
}

func anyPrefixContains(prefixes []netip.Prefix, addr netip.Addr) bool {
	for _, p := range prefixes {
		if prefixContains(p, addr) {
			return true
		}
	}

	return false
}
