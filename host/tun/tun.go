// Copyright 2026
// license that can be found in the LICENSE file.

package tun

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

type tunProvider interface {
	create(ctx context.Context, opts *normalizedTunOpts, allowUpdate bool) (*CreatedTunNetInterface, error)
	destroyByName(ctx context.Context, name string) error
}

// CreateTunNetInterface creates a persistent TUN/TAP network interface configured according to opts.
// If index is provided, the device is named "<NamePrefix><index[0]>" (default "tun0"); otherwise the kernel
// allocates the lowest available index.
// If the target interface already exists, its active configuration is verified against opts: matching settings
// return the existing interface without error, while any mismatch returns an error wrapping [ErrAlreadyExistsMismatch].
func CreateTunNetInterface(ctx context.Context, opts *TunOpts, index ...int) (*CreatedTunNetInterface, error) {
	ctx = normalizeCtx(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	norm, err := normalizeOpts(opts, index)
	if err != nil {
		return nil, err
	}

	p, err := newOSTunProvider()
	if err != nil {
		return nil, err
	}

	return p.create(ctx, norm, false)
}

// CreateOrUpdateTunNetInterface creates a persistent TUN/TAP network interface or updates it in-place
// if it already exists with differing MTU, IP addresses, link state, or routes.
func CreateOrUpdateTunNetInterface(ctx context.Context, opts *TunOpts, index ...int) (*CreatedTunNetInterface, error) {
	ctx = normalizeCtx(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	norm, err := normalizeOpts(opts, index)
	if err != nil {
		return nil, err
	}

	p, err := newOSTunProvider()
	if err != nil {
		return nil, err
	}

	return p.create(ctx, norm, true)
}

// DestroyTunNetInterfaceByIndex removes the persistent TUN/TAP interface named "tun<index>".
// It returns nil if the interface does not exist.
func DestroyTunNetInterfaceByIndex(ctx context.Context, index int) error {
	if err := validateTunIndex(DefaultNamePrefix, index); err != nil {
		return err
	}

	return DestroyTunNetInterfaceByName(ctx, fmt.Sprintf("%s%d", DefaultNamePrefix, index))
}

// DestroyTunNetInterfaceByName removes the persistent TUN/TAP interface identified by name (for example, "tun0").
// It returns nil if the interface does not exist.
func DestroyTunNetInterfaceByName(ctx context.Context, name string) error {
	if name == "" {
		return fmt.Errorf("%w: interface name is empty", ErrInvalidConfig)
	}

	ctx = normalizeCtx(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}

	p, err := newOSTunProvider()
	if err != nil {
		return err
	}

	return p.destroyByName(ctx, name)
}

// DestroyTunNetInterfaceByPath removes a persistent TUN/TAP interface referenced by a sysfs or device path
// (such as "/sys/class/net/tun0" or "/dev/tun0").
// Passing the shared control node "/dev/net/tun" returns an error because it does not identify a single interface.
func DestroyTunNetInterfaceByPath(ctx context.Context, devPath string) error {
	cleaned := filepath.Clean(devPath)
	if cleaned == "" || cleaned == "." || cleaned == "/" {
		return fmt.Errorf("%w: invalid device path '%s'", ErrInvalidConfig, devPath)
	}

	if cleaned == DefaultDevPath {
		return fmt.Errorf("%w: shared control device '%s' does not identify a specific tun interface; use DestroyTunNetInterfaceByName or DestroyTunNetInterfaceByIndex", ErrInvalidConfig, devPath)
	}

	base := filepath.Base(cleaned)
	if base == "" || base == "." || base == "/" {
		return fmt.Errorf("%w: cannot extract interface name from path '%s'", ErrInvalidConfig, devPath)
	}

	return DestroyTunNetInterfaceByName(ctx, base)
}

func parseTunIndexFromName(name, prefix string) (int, error) {
	if !strings.HasPrefix(name, prefix) {
		return -1, fmt.Errorf("interface name '%s' does not have expected prefix '%s'", name, prefix)
	}

	numPart := strings.TrimPrefix(name, prefix)
	idx, err := strconv.Atoi(numPart)
	if err != nil || idx < 0 {
		return -1, fmt.Errorf("cannot parse numeric index from interface name '%s'", name)
	}

	return idx, nil
}

func normalizeCtx(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
