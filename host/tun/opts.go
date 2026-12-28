// Copyright 2026
// license that can be found in the LICENSE file.

package tun

import (
	"fmt"
	"math"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"github.com/name212/netpacket/host/route"
)

// Default device path, prefix, and kernel bounds for TUN/TAP interfaces.
const (
	DefaultDevPath    = "/dev/net/tun"
	DefaultNamePrefix = "tun"
	DefaultDevMode    = os.FileMode(0o600)

	MinMTU      = 68
	MaxMTU      = math.MaxUint16
	MaxTunIndex = 65535

	// Linux IFNAMSIZ is 16 bytes including the trailing NUL terminator.
	maxIfNameLen = 15
)

// UpstreamTun describes the remote peer endpoint and subnet of a point-to-point tunnel.
// When [TunOpts.BindAddr] is unset, a non-conflicting local IP prefix is automatically allocated from Net.
type UpstreamTun struct {
	// Addr is the IP address of the remote tunnel endpoint (for example, 10.0.1.1).
	Addr netip.Addr
	// Net is the tunnel subnet CIDR prefix (for example, 10.0.1.1/24 or 10.0.1.0/24).
	Net netip.Prefix
}

// TunOpts configures creation or update of a Linux TUN/TAP network interface.
type TunOpts struct {
	// DevPath is the path to the TUN control character device (defaults to "/dev/net/tun").
	DevPath string
	// NamePrefix is the interface name prefix before the numeric index (defaults to "tun").
	NamePrefix string
	// BindAddr is the primary local IP address and prefix assigned to the interface.
	// If invalid/unset and Upstream is provided, a free address is derived from Upstream.Net.
	BindAddr netip.Prefix
	// AdditionalBindAddrs holds optional secondary IPv4/IPv6 prefixes to assign to the interface.
	AdditionalBindAddrs []netip.Prefix
	// PeerAddr sets the point-to-point remote IFA_ADDRESS when configured.
	PeerAddr netip.Addr
	// Upstream holds remote tunnel endpoint settings used to auto-allocate BindAddr when omitted.
	Upstream *UpstreamTun
	// MTU sets the interface MTU in bytes; 0 keeps the kernel default (1500).
	MTU int
	// NoPacketInfo controls IFF_NO_PI (omitting the 4-byte packet info header). Defaults to true when nil.
	NoPacketInfo *bool
	// TapMode creates an Ethernet Layer 2 TAP device (IFF_TAP) instead of a Layer 3 TUN device (IFF_TUN).
	TapMode bool
	// Down keeps the interface administratively down after creation when true; by default it is brought UP.
	Down bool
	// OwnerUID sets the owner UID via TUNSETOWNER when non-nil.
	OwnerUID *int
	// GroupGID sets the owner GID via TUNSETGROUP when non-nil.
	GroupGID *int
	// CreateDevNode creates DevPath via mknod(c 10:200) if missing when true.
	CreateDevNode bool
	// ChownDevNode also applies chown(OwnerUID, GroupGID) to DevPath when true.
	ChownDevNode bool
	// Routes specifies optional routes to install via the created interface (or specified gateway).
	Routes []route.Route
}

// TunOpt mutates [TunOpts].
type TunOpt func(*TunOpts)

// NewTunOpts builds [TunOpts] with functional options applied.
func NewTunOpts(opts ...TunOpt) *TunOpts {
	o := &TunOpts{}
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
	return o
}

// WithDevPath overrides the TUN character device path (default "/dev/net/tun").
func WithDevPath(p string) TunOpt {
	return func(o *TunOpts) {
		o.DevPath = p
	}
}

// WithNamePrefix overrides the interface name prefix (default "tun").
func WithNamePrefix(prefix string) TunOpt {
	return func(o *TunOpts) {
		o.NamePrefix = prefix
	}
}

// WithBindAddr sets the primary local IP prefix for the TUN interface.
func WithBindAddr(prefix netip.Prefix) TunOpt {
	return func(o *TunOpts) {
		o.BindAddr = prefix
	}
}

// WithAdditionalBindAddrs appends secondary IP prefixes to assign to the TUN interface.
func WithAdditionalBindAddrs(prefixes ...netip.Prefix) TunOpt {
	return func(o *TunOpts) {
		o.AdditionalBindAddrs = append(o.AdditionalBindAddrs, prefixes...)
	}
}

// WithPeerAddr sets the point-to-point peer address (IFA_ADDRESS).
func WithPeerAddr(peer netip.Addr) TunOpt {
	return func(o *TunOpts) {
		o.PeerAddr = peer
	}
}

// WithUpstream configures the remote tunnel endpoint and subnet for automatic local IP selection.
func WithUpstream(addr netip.Addr, netPrefix netip.Prefix) TunOpt {
	return func(o *TunOpts) {
		o.Upstream = &UpstreamTun{
			Addr: addr,
			Net:  netPrefix,
		}
	}
}

// WithMTU sets a custom MTU in bytes (0 keeps the kernel default).
func WithMTU(mtu int) TunOpt {
	return func(o *TunOpts) {
		o.MTU = mtu
	}
}

// WithNoPacketInfo explicitly sets whether IFF_NO_PI is enabled (true omits the 4-byte PI header).
func WithNoPacketInfo(noPI bool) TunOpt {
	return func(o *TunOpts) {
		o.NoPacketInfo = &noPI
	}
}

// WithTapMode configures Layer 2 TAP mode (IFF_TAP) instead of Layer 3 TUN mode (IFF_TUN).
func WithTapMode(tap bool) TunOpt {
	return func(o *TunOpts) {
		o.TapMode = tap
	}
}

// WithDown leaves the interface administratively down after creation.
func WithDown(down bool) TunOpt {
	return func(o *TunOpts) {
		o.Down = down
	}
}

// WithOwnerUID sets the owner UID for TUNSETOWNER (and DevPath if ChownDevNode is enabled).
func WithOwnerUID(uid int) TunOpt {
	return func(o *TunOpts) {
		o.OwnerUID = &uid
	}
}

// WithGroupGID sets the group GID for TUNSETGROUP (and DevPath if ChownDevNode is enabled).
func WithGroupGID(gid int) TunOpt {
	return func(o *TunOpts) {
		o.GroupGID = &gid
	}
}

// WithCreateDevNode enables automatic creation of /dev/net/tun (mknod c 10:200) when missing.
func WithCreateDevNode(create bool) TunOpt {
	return func(o *TunOpts) {
		o.CreateDevNode = create
	}
}

// WithChownDevNode enables chown on the TUN control device file to OwnerUID/GroupGID.
func WithChownDevNode(chown bool) TunOpt {
	return func(o *TunOpts) {
		o.ChownDevNode = chown
	}
}

// WithRoutes appends routes to install after the TUN interface is configured.
func WithRoutes(routes ...route.Route) TunOpt {
	return func(o *TunOpts) {
		o.Routes = append(o.Routes, routes...)
	}
}

type normalizedTunOpts struct {
	devPath            string
	namePrefix         string
	bindPrefix         netip.Prefix
	additionalPrefixes []netip.Prefix
	peerAddr           netip.Addr
	mtu                int
	noPacketInfo       bool
	tapMode            bool
	up                 bool
	ownerUID           *int
	groupGID           *int
	createDevNode      bool
	chownDevNode       bool
	routes             []route.Route
	hasExplicitIndex   bool
	explicitIndex      int
}

func normalizeOpts(opts *TunOpts, index []int) (*normalizedTunOpts, error) {
	if opts == nil {
		opts = &TunOpts{}
	}

	res := &normalizedTunOpts{
		devPath:       opts.DevPath,
		namePrefix:    opts.NamePrefix,
		mtu:           opts.MTU,
		noPacketInfo:  true,
		tapMode:       opts.TapMode,
		up:            !opts.Down,
		ownerUID:      opts.OwnerUID,
		groupGID:      opts.GroupGID,
		createDevNode: opts.CreateDevNode,
		chownDevNode:  opts.ChownDevNode,
	}

	if res.devPath == "" {
		res.devPath = DefaultDevPath
	}

	if res.namePrefix == "" {
		res.namePrefix = DefaultNamePrefix
	}

	if strings.ContainsAny(res.namePrefix, "/% \t\n\x00") {
		return nil, fmt.Errorf("%w: invalid name prefix '%s'", ErrInvalidConfig, res.namePrefix)
	}

	if opts.NoPacketInfo != nil {
		res.noPacketInfo = *opts.NoPacketInfo
	}

	if len(index) > 0 {
		idx := index[0]
		if err := validateTunIndex(res.namePrefix, idx); err != nil {
			return nil, err
		}
		res.hasExplicitIndex = true
		res.explicitIndex = idx
	} else if len(res.namePrefix)+2 > maxIfNameLen {
		return nil, fmt.Errorf("%w: name prefix '%s' too long for IFNAMSIZ", ErrInvalidConfig, res.namePrefix)
	}

	if res.mtu != 0 && (res.mtu < MinMTU || res.mtu > MaxMTU) {
		return nil, fmt.Errorf("%w: mtu %d must be 0 or in range [%d..%d]", ErrInvalidConfig, res.mtu, MinMTU, MaxMTU)
	}

	if opts.OwnerUID != nil && *opts.OwnerUID < 0 {
		return nil, fmt.Errorf("%w: owner uid %d must be >= 0", ErrInvalidConfig, *opts.OwnerUID)
	}

	if opts.GroupGID != nil && *opts.GroupGID < 0 {
		return nil, fmt.Errorf("%w: group gid %d must be >= 0", ErrInvalidConfig, *opts.GroupGID)
	}

	bindPrefix, err := resolveBindPrefix(opts)
	if err != nil {
		return nil, err
	}
	res.bindPrefix = bindPrefix

	for _, p := range opts.AdditionalBindAddrs {
		if !p.IsValid() {
			return nil, fmt.Errorf("%w: invalid additional bind prefix", ErrInvalidConfig)
		}
		res.additionalPrefixes = append(res.additionalPrefixes, netip.PrefixFrom(p.Addr().Unmap(), p.Bits()))
	}

	if opts.PeerAddr.IsValid() {
		res.peerAddr = opts.PeerAddr.Unmap()
	}

	if len(opts.Routes) > 0 {
		res.routes = make([]route.Route, len(opts.Routes))
		copy(res.routes, opts.Routes)
	}

	return res, nil
}

func validateTunIndex(prefix string, index int) error {
	if index < 0 || index > MaxTunIndex {
		return fmt.Errorf("%w: tun index %d must be in range [0..%d]", ErrInvalidConfig, index, MaxTunIndex)
	}

	if len(prefix)+len(strconv.Itoa(index)) > maxIfNameLen {
		return fmt.Errorf("%w: interface name '%s%d' exceeds %d bytes", ErrInvalidConfig, prefix, index, maxIfNameLen)
	}

	return nil
}

func resolveBindPrefix(opts *TunOpts) (netip.Prefix, error) {
	if opts.BindAddr.IsValid() {
		return netip.PrefixFrom(opts.BindAddr.Addr().Unmap(), opts.BindAddr.Bits()), nil
	}

	if opts.Upstream == nil {
		return netip.Prefix{}, nil
	}

	upNet := opts.Upstream.Net
	upAddr := opts.Upstream.Addr

	if !upNet.IsValid() {
		if upAddr.IsValid() {
			return netip.Prefix{}, fmt.Errorf("%w: upstream addr %s provided without valid upstream net", ErrInvalidConfig, upAddr)
		}
		return netip.Prefix{}, nil
	}

	unmappedNet := netip.PrefixFrom(upNet.Addr().Unmap(), upNet.Bits())
	var avoid netip.Addr
	if upAddr.IsValid() {
		avoid = upAddr.Unmap()
		if avoid.Is6() != unmappedNet.Addr().Is6() {
			return netip.Prefix{}, fmt.Errorf("%w: upstream addr %s family does not match upstream net %s", ErrInvalidConfig, avoid, unmappedNet)
		}
	} else if unmappedNet.Addr() != unmappedNet.Masked().Addr() {
		// When Upstream.Net was passed as "10.0.1.1/24" without Upstream.Addr, avoid 10.0.1.1 as well.
		avoid = unmappedNet.Addr()
	}

	allocated, err := allocateLocalAddrInPrefix(unmappedNet, avoid)
	if err != nil {
		return netip.Prefix{}, err
	}
	return netip.PrefixFrom(allocated, unmappedNet.Bits()), nil
}

func allocateLocalAddrInPrefix(prefix netip.Prefix, avoid netip.Addr) (netip.Addr, error) {
	masked := prefix.Masked()
	netAddr := masked.Addr()
	bits := masked.Bits()
	maxBits := netAddr.BitLen()
	// Single-host prefix (/32 or /128): only one address exists.
	if bits == maxBits {
		if avoid.IsValid() && netAddr == avoid {
			return netip.Addr{}, fmt.Errorf("%w: no free host address in single-host prefix %s", ErrInvalidConfig, prefix)
		}
		return netAddr, nil
	}
	// Point-to-point /31 (IPv4) or /127 (IPv6): both addresses are valid host endpoints.
	isP2P := (netAddr.Is4() && bits == 31) || (netAddr.Is6() && bits == 127)
	var bcast netip.Addr
	if netAddr.Is4() && !isP2P {
		bcast = lastAddrInPrefix(masked)
	}
	candidate := netAddr
	if !isP2P {
		candidate = candidate.Next()
	}
	for candidate.IsValid() && masked.Contains(candidate) {
		if (!bcast.IsValid() || candidate != bcast) && (!avoid.IsValid() || candidate != avoid) {
			return candidate, nil
		}
		candidate = candidate.Next()
	}
	return netip.Addr{}, fmt.Errorf("%w: cannot allocate free local IP in %s (avoiding %s)", ErrInvalidConfig, prefix, avoid)
}

func lastAddrInPrefix(masked netip.Prefix) netip.Addr {
	raw := masked.Addr().AsSlice()
	out := make([]byte, len(raw))
	copy(out, raw)
	bits := masked.Bits()
	for i := bits; i < len(out)*8; i++ {
		out[i/8] |= 1 << (7 - uint(i%8))
	}
	addr, _ := netip.AddrFromSlice(out)
	return addr
}
