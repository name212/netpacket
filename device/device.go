// Copyright 2026
// license that can be found in the LICENSE file.

package device

import (
	"context"
	"fmt"
)

type provider interface {
	interfaces(ctx context.Context) ([]*NetInterface, error)
}

// NetInterfaces discovers and returns all network interfaces present in the system.
func NetInterfaces(ctx context.Context) ([]*NetInterface, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	p, err := newOSProvider()
	if err != nil {
		return nil, err
	}

	return p.interfaces(ctx)
}

// NetInterfaceMap returns all system network interfaces keyed by [NetInterface.Name],
// along with the name of the default interface (or empty string if none is marked default).
func NetInterfaceMap(ctx context.Context) (map[string]*NetInterface, string, error) {
	ifaces, err := NetInterfaces(ctx)
	if err != nil {
		return nil, "", err
	}

	res := make(map[string]*NetInterface, len(ifaces))
	defaultName := ""

	for _, iface := range ifaces {
		if iface == nil {
			continue
		}

		res[iface.Name] = iface
		if iface.IsDefault && defaultName == "" {
			defaultName = iface.Name
		}
	}

	return res, defaultName, nil
}

// DefaultNetInterface returns the primary network interface carrying the system default route.
// It returns an error wrapping [ErrNotFound] if no default interface exists.
func DefaultNetInterface(ctx context.Context) (*NetInterface, error) {
	ifaces, err := NetInterfaces(ctx)
	if err != nil {
		return nil, err
	}

	for _, iface := range ifaces {
		if iface != nil && iface.IsDefault {
			return iface, nil
		}
	}

	return nil, fmt.Errorf("default %w", ErrNotFound)
}

// LoopbackNetNetInterface returns the first loopback network interface in the system.
// It returns an error wrapping [ErrNotFound] if no loopback interface exists.
func LoopbackNetNetInterface(ctx context.Context) (*NetInterface, error) {
	ifaces, err := NetInterfaces(ctx)
	if err != nil {
		return nil, err
	}

	for _, iface := range ifaces {
		if iface != nil && iface.IsLoopback {
			return iface, nil
		}
	}

	return nil, fmt.Errorf("loopback %w", ErrNotFound)
}
