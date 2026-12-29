// Copyright 2026
// license that can be found in the LICENSE file.

//go:build linux

package tun

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/name212/netpacket/host"
	"github.com/name212/netpacket/host/iface"
	"github.com/name212/netpacket/host/internal/netlink"
	"github.com/name212/netpacket/host/route"
)

const (
	// Linux TUN/TAP ioctl constants (<linux/if_tun.h>).
	ioctlTunSetIFF     = 0x400454ca
	ioctlTunSetPersist = 0x400454cb
	ioctlTunSetOwner   = 0x400454cc
	ioctlTunSetGroup   = 0x400454ce

	iffTUN  = 0x0001
	iffTAP  = 0x0002
	iffNoPI = 0x1000

	sizeofIfReq = 40
)

type ifReqFlags struct {
	name  [syscall.IFNAMSIZ]byte
	flags uint16
	pad   [sizeofIfReq - syscall.IFNAMSIZ - 2]byte
}

type linuxTunProvider struct{}

func newOSTunProvider() (tunProvider, error) {
	return &linuxTunProvider{}, nil
}

func (p *linuxTunProvider) create(ctx context.Context, opts *normalizedTunOpts, allowUpdate bool) (*CreatedTunNetInterface, error) {
	if err := ensureTunControlDevice(opts); err != nil {
		return nil, err
	}

	if opts.hasExplicitIndex {
		targetName := fmt.Sprintf("%s%d", opts.namePrefix, opts.explicitIndex)
		existing, err := host.FindNetInterfaceByName(ctx, targetName)
		if err == nil && existing != nil {
			return p.handleExisting(ctx, opts, existing, opts.explicitIndex, allowUpdate)
		}
		if err != nil && !errors.Is(err, host.ErrNotFound) {
			return nil, fmt.Errorf("check existing interface '%s': %w", targetName, err)
		}
	}

	reqPattern := opts.namePrefix + "%d"
	if opts.hasExplicitIndex {
		reqPattern = fmt.Sprintf("%s%d", opts.namePrefix, opts.explicitIndex)
	}

	createdName, err := createPersistentTunDevice(opts, reqPattern)
	if err != nil {
		return nil, err
	}

	tunIdx, err := parseTunIndexFromName(createdName, opts.namePrefix)
	if err != nil {
		return nil, err
	}

	if err := p.applyNetworkSettings(ctx, createdName, opts, false); err != nil {
		return nil, err
	}

	iface, _ := host.FindNetInterfaceByName(ctx, createdName)

	return &CreatedTunNetInterface{
		DevPath:    opts.devPath,
		TunIndex:   tunIdx,
		Name:       createdName,
		BindPrefix: opts.bindPrefix,
		Interface:  iface,
	}, nil
}

func (p *linuxTunProvider) handleExisting(
	ctx context.Context,
	opts *normalizedTunOpts,
	existing *iface.NetInterface,
	tunIdx int,
	allowUpdate bool,
) (*CreatedTunNetInterface, error) {
	diffs := compareInterfaceWithOpts(ctx, existing, opts)

	if len(diffs) > 0 && !allowUpdate {
		return nil, fmt.Errorf("%w '%s': %s", ErrAlreadyExistsMismatch, existing.Name, strings.Join(diffs, "; "))
	}

	if len(diffs) > 0 || opts.ownerUID != nil || opts.groupGID != nil {
		if err := updateTunOwnershipIfNeeded(opts, existing.Name); err != nil {
			return nil, err
		}

		if err := p.applyNetworkSettings(ctx, existing.Name, opts, true); err != nil {
			return nil, err
		}
	}

	refreshed, err := host.FindNetInterfaceByName(ctx, existing.Name)
	if err != nil {
		refreshed = existing
	}

	return &CreatedTunNetInterface{
		DevPath:    opts.devPath,
		TunIndex:   tunIdx,
		Name:       existing.Name,
		BindPrefix: opts.bindPrefix,
		Interface:  refreshed,
	}, nil
}

func (p *linuxTunProvider) destroyByName(ctx context.Context, name string) error {
	existing, err := host.FindNetInterfaceByName(ctx, name)
	if err != nil {
		if errors.Is(err, host.ErrNotFound) {
			return nil
		}
		return fmt.Errorf("lookup interface '%s' before destroy: %w", name, err)
	}

	// Clear persistent flag if control device is accessible; ignore ENODEV/ENOENT if already transient.
	_ = clearTunPersist(DefaultDevPath, existing.Name)

	nl, err := netlink.OpenRouteSocket()
	if err != nil {
		return err
	}
	defer func() {
		_ = nl.Close()
	}()

	ifIdx, err := resolveIfIndexByName(ctx, nl, existing.Name)
	if err != nil {
		if errors.Is(err, syscall.ENODEV) {
			return nil
		}
		return err
	}

	payload := make([]byte, syscall.SizeofIfInfomsg)
	netlink.NativeEndian.PutUint32(payload[4:8], uint32(ifIdx))

	if err := nl.Request(ctx, syscall.RTM_DELLINK, 0, payload); err != nil {
		if errors.Is(err, syscall.ENODEV) || errors.Is(err, syscall.ENOENT) {
			return nil
		}
		return fmt.Errorf("delete link '%s': %w", existing.Name, err)
	}

	return nil
}

func (p *linuxTunProvider) applyNetworkSettings(ctx context.Context, ifName string, opts *normalizedTunOpts, syncExisting bool) error {
	nl, err := netlink.OpenRouteSocket()
	if err != nil {
		return err
	}
	defer func() {
		_ = nl.Close()
	}()

	ifIdx, err := resolveIfIndexByName(ctx, nl, ifName)
	if err != nil {
		return err
	}

	if opts.mtu > 0 {
		if err := setLinkMTU(ctx, nl, ifIdx, opts.mtu); err != nil {
			return fmt.Errorf("set mtu %d on '%s': %w", opts.mtu, ifName, err)
		}
	}

	if syncExisting {
		if err := syncInterfaceAddresses(ctx, nl, ifIdx, ifName, opts); err != nil {
			return err
		}
	} else {
		if err := addDesiredAddresses(ctx, nl, ifIdx, ifName, opts); err != nil {
			return err
		}
	}

	if err := setLinkUpState(ctx, nl, ifIdx, opts.up); err != nil {
		return fmt.Errorf("set link state up=%v on '%s': %w", opts.up, ifName, err)
	}

	for _, r := range opts.routes {
		rt := r
		if rt.OutIface == "" && rt.OutIfaceIndex <= 0 {
			rt.OutIface = ifName
			rt.OutIfaceIndex = ifIdx
		}
		if err := route.ReplaceRoute(ctx, rt); err != nil {
			return fmt.Errorf("apply route %s via '%s': %w", rt.Dst, ifName, err)
		}
	}

	return nil
}

func ensureTunControlDevice(opts *normalizedTunOpts) error {
	st, err := os.Stat(opts.devPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) || !opts.createDevNode {
			return fmt.Errorf("stat tun device '%s': %w", opts.devPath, err)
		}

		dir := filepath.Dir(opts.devPath)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create tun device dir '%s': %w", dir, err)
		}

		// Linux misc character device major 10, minor 200 (/dev/net/tun).
		devNum := int((10 << 8) | 200)
		if err := syscall.Mknod(opts.devPath, syscall.S_IFCHR|uint32(DefaultDevMode), devNum); err != nil && !errors.Is(err, os.ErrExist) {
			return fmt.Errorf("mknod '%s': %w", opts.devPath, err)
		}

		if err := os.Chmod(opts.devPath, DefaultDevMode); err != nil {
			return fmt.Errorf("chmod '%s': %w", opts.devPath, err)
		}
	} else if st.Mode()&os.ModeCharDevice == 0 {
		return fmt.Errorf("%w: '%s' exists and is not a character device", ErrInvalidConfig, opts.devPath)
	}

	if opts.chownDevNode && (opts.ownerUID != nil || opts.groupGID != nil) {
		uid := -1
		gid := -1
		if opts.ownerUID != nil {
			uid = *opts.ownerUID
		}
		if opts.groupGID != nil {
			gid = *opts.groupGID
		}
		if err := os.Chown(opts.devPath, uid, gid); err != nil {
			return fmt.Errorf("chown '%s' to %d:%d: %w", opts.devPath, uid, gid, err)
		}
	}

	return nil
}

func buildTunIoctlFlags(opts *normalizedTunOpts) uint16 {
	var flags uint16 = iffTUN
	if opts.tapMode {
		flags = iffTAP
	}
	if opts.noPacketInfo {
		flags |= iffNoPI
	}
	return flags
}

func createPersistentTunDevice(opts *normalizedTunOpts, ifNamePattern string) (string, error) {
	fd, err := syscall.Open(opts.devPath, syscall.O_RDWR|syscall.O_CLOEXEC, 0)
	if err != nil {
		return "", fmt.Errorf("open tun device '%s': %w", opts.devPath, err)
	}
	defer func() {
		_ = syscall.Close(fd)
	}()

	var req ifReqFlags
	copy(req.name[:], ifNamePattern)
	req.flags = buildTunIoctlFlags(opts)

	if err := ioctlPtr(fd, ioctlTunSetIFF, unsafe.Pointer(&req)); err != nil {
		return "", fmt.Errorf("ioctl TUNSETIFF '%s': %w", ifNamePattern, err)
	}

	assignedName := netlink.ParseCString(req.name[:])

	if opts.ownerUID != nil {
		if err := ioctlInt(fd, ioctlTunSetOwner, uintptr(*opts.ownerUID)); err != nil {
			return "", fmt.Errorf("ioctl TUNSETOWNER %d on '%s': %w", *opts.ownerUID, assignedName, err)
		}
	}

	if opts.groupGID != nil {
		if err := ioctlInt(fd, ioctlTunSetGroup, uintptr(*opts.groupGID)); err != nil {
			return "", fmt.Errorf("ioctl TUNSETGROUP %d on '%s': %w", *opts.groupGID, assignedName, err)
		}
	}

	if err := ioctlInt(fd, ioctlTunSetPersist, 1); err != nil {
		return "", fmt.Errorf("ioctl TUNSETPERSIST on '%s': %w", assignedName, err)
	}

	return assignedName, nil
}

func updateTunOwnershipIfNeeded(opts *normalizedTunOpts, ifName string) error {
	if opts.ownerUID == nil && opts.groupGID == nil {
		return nil
	}

	fd, err := syscall.Open(opts.devPath, syscall.O_RDWR|syscall.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("open tun device '%s' for ownership update: %w", opts.devPath, err)
	}
	defer func() {
		_ = syscall.Close(fd)
	}()

	var req ifReqFlags
	copy(req.name[:], ifName)
	req.flags = buildTunIoctlFlags(opts)

	if err := ioctlPtr(fd, ioctlTunSetIFF, unsafe.Pointer(&req)); err != nil {
		return fmt.Errorf("ioctl TUNSETIFF '%s' for ownership update: %w", ifName, err)
	}

	if opts.ownerUID != nil {
		if err := ioctlInt(fd, ioctlTunSetOwner, uintptr(*opts.ownerUID)); err != nil {
			return fmt.Errorf("ioctl TUNSETOWNER %d on '%s': %w", *opts.ownerUID, ifName, err)
		}
	}

	if opts.groupGID != nil {
		if err := ioctlInt(fd, ioctlTunSetGroup, uintptr(*opts.groupGID)); err != nil {
			return fmt.Errorf("ioctl TUNSETGROUP %d on '%s': %w", *opts.groupGID, ifName, err)
		}
	}

	return nil
}

func clearTunPersist(devPath, ifName string) error {
	fd, err := syscall.Open(devPath, syscall.O_RDWR|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer func() {
		_ = syscall.Close(fd)
	}()

	var req ifReqFlags
	copy(req.name[:], ifName)
	req.flags = iffTUN | iffNoPI

	if err := ioctlPtr(fd, ioctlTunSetIFF, unsafe.Pointer(&req)); err != nil {
		return err
	}

	return ioctlInt(fd, ioctlTunSetPersist, 0)
}

func ioctlPtr(fd int, req uint, arg unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(req), uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}

func ioctlInt(fd int, req uint, arg uintptr) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(req), arg)
	if errno != 0 {
		return errno
	}
	return nil
}

func resolveIfIndexByName(ctx context.Context, nl *netlink.Socket, name string) (int, error) {
	msg, err := nl.GetLinkByName(ctx, name)
	if err != nil {
		return 0, fmt.Errorf("get link '%s': %w", name, err)
	}
	if len(msg.Data) < syscall.SizeofIfInfomsg {
		return 0, fmt.Errorf("short ifinfomsg for '%s'", name)
	}
	return int(int32(netlink.NativeEndian.Uint32(msg.Data[4:8]))), nil
}

func setLinkMTU(ctx context.Context, nl *netlink.Socket, ifIdx, mtu int) error {
	buf := make([]byte, syscall.SizeofIfInfomsg)
	netlink.NativeEndian.PutUint32(buf[4:8], uint32(ifIdx))
	buf = netlink.AppendRtAttrUint32(buf, syscall.IFLA_MTU, uint32(mtu))
	return nl.Request(ctx, syscall.RTM_NEWLINK, 0, buf)
}

func setLinkUpState(ctx context.Context, nl *netlink.Socket, ifIdx int, up bool) error {
	buf := make([]byte, syscall.SizeofIfInfomsg)
	netlink.NativeEndian.PutUint32(buf[4:8], uint32(ifIdx))
	var flags uint32
	if up {
		flags = syscall.IFF_UP
	}
	netlink.NativeEndian.PutUint32(buf[8:12], flags)
	netlink.NativeEndian.PutUint32(buf[12:16], syscall.IFF_UP)
	return nl.Request(ctx, syscall.RTM_NEWLINK, 0, buf)
}

func desiredPrefixes(opts *normalizedTunOpts) []netip.Prefix {
	var list []netip.Prefix
	if opts.bindPrefix.IsValid() {
		list = append(list, opts.bindPrefix)
	}
	list = append(list, opts.additionalPrefixes...)
	return list
}

func addDesiredAddresses(ctx context.Context, nl *netlink.Socket, ifIdx int, ifName string, opts *normalizedTunOpts) error {
	for i, p := range desiredPrefixes(opts) {
		var peer netip.Addr
		if i == 0 && opts.peerAddr.IsValid() && opts.peerAddr.Is6() == p.Addr().Is6() {
			peer = opts.peerAddr
		}
		if err := modifyInterfaceAddr(ctx, nl, ifIdx, p, peer, true); err != nil {
			return fmt.Errorf("add address %s to '%s': %w", p, ifName, err)
		}
	}
	return nil
}

func syncInterfaceAddresses(ctx context.Context, nl *netlink.Socket, ifIdx int, ifName string, opts *normalizedTunOpts) error {
	existing, err := host.FindNetInterfaceByName(ctx, ifName)
	if err != nil {
		return addDesiredAddresses(ctx, nl, ifIdx, ifName, opts)
	}
	desired := desiredPrefixes(opts)
	desiredSet := make(map[netip.Prefix]struct{}, len(desired))
	for _, p := range desired {
		desiredSet[p] = struct{}{}
	}
	current := collectInterfacePrefixes(existing)
	currentSet := make(map[netip.Prefix]struct{}, len(current))
	for _, p := range current {
		currentSet[p] = struct{}{}
		if _, keep := desiredSet[p]; !keep {
			if err := modifyInterfaceAddr(ctx, nl, ifIdx, p, netip.Addr{}, false); err != nil {
				return fmt.Errorf("remove obsolete address %s from '%s': %w", p, ifName, err)
			}
		}
	}
	for i, p := range desired {
		if _, exists := currentSet[p]; exists {
			continue
		}
		var peer netip.Addr
		if i == 0 && opts.peerAddr.IsValid() && opts.peerAddr.Is6() == p.Addr().Is6() {
			peer = opts.peerAddr
		}
		if err := modifyInterfaceAddr(ctx, nl, ifIdx, p, peer, true); err != nil {
			return fmt.Errorf("add address %s to '%s': %w", p, ifName, err)
		}
	}
	return nil
}

func modifyInterfaceAddr(ctx context.Context, nl *netlink.Socket, ifIdx int, prefix netip.Prefix, peer netip.Addr, add bool) error {
	addr := prefix.Addr().Unmap()
	family := uint8(syscall.AF_INET)
	if addr.Is6() {
		family = syscall.AF_INET6
	}
	buf := make([]byte, syscall.SizeofIfAddrmsg)
	buf[0] = family
	buf[1] = uint8(prefix.Bits())
	buf[3] = syscall.RT_SCOPE_UNIVERSE
	if addr.IsLoopback() {
		buf[3] = syscall.RT_SCOPE_HOST
	}
	netlink.NativeEndian.PutUint32(buf[4:8], uint32(ifIdx))
	localBytes := addr.AsSlice()
	remoteBytes := localBytes
	if peer.IsValid() {
		remoteBytes = peer.Unmap().AsSlice()
	}
	buf = netlink.AppendRtAttr(buf, syscall.IFA_LOCAL, localBytes)
	buf = netlink.AppendRtAttr(buf, syscall.IFA_ADDRESS, remoteBytes)
	if add {
		return nl.Request(ctx, syscall.RTM_NEWADDR, syscall.NLM_F_CREATE|syscall.NLM_F_REPLACE, buf)
	}
	err := nl.Request(ctx, syscall.RTM_DELADDR, 0, buf)
	if errors.Is(err, syscall.EADDRNOTAVAIL) {
		return nil
	}
	return err
}

func collectInterfacePrefixes(iface *iface.NetInterface) []netip.Prefix {
	if iface == nil {
		return nil
	}
	var out []netip.Prefix
	if iface.V4Addr.IsValid() {
		out = append(out, iface.V4Addr)
	}
	out = append(out, iface.AdditionalV4Addreses...)
	if iface.V6Addr.IsValid() {
		out = append(out, iface.V6Addr)
	}
	out = append(out, iface.AdditionalV6Addreses...)
	return out
}

func compareInterfaceWithOpts(ctx context.Context, existing *iface.NetInterface, opts *normalizedTunOpts) []string {
	var diffs []string
	if opts.mtu > 0 && existing.MTU != opts.mtu {
		diffs = append(diffs, fmt.Sprintf("mtu mismatch: got %d, want %d", existing.MTU, opts.mtu))
	}
	if opts.up && !existing.IsUp() {
		diffs = append(diffs, fmt.Sprintf("state mismatch: got %s, want up", existing.State))
	} else if !opts.up && !existing.IsDown() {
		diffs = append(diffs, fmt.Sprintf("state mismatch: got %s, want down", existing.State))
	}
	desired := desiredPrefixes(opts)
	current := collectInterfacePrefixes(existing)
	if len(desired) != len(current) {
		diffs = append(diffs, fmt.Sprintf("addresses count mismatch: got %d, want %d", len(current), len(desired)))
	} else {
		currentSet := make(map[netip.Prefix]struct{}, len(current))
		for _, p := range current {
			currentSet[p] = struct{}{}
		}
		for _, want := range desired {
			if _, ok := currentSet[want]; !ok {
				diffs = append(diffs, fmt.Sprintf("missing address %s", want))
			}
		}
	}
	for _, r := range opts.routes {
		rt := r
		if rt.OutIface == "" && rt.OutIfaceIndex <= 0 {
			rt.OutIface = existing.Name
		}
		ok, err := route.HasRoute(ctx, rt)
		if err != nil || !ok {
			diffs = append(diffs, fmt.Sprintf("missing route %s", rt.Dst))
		}
	}
	return diffs
}
