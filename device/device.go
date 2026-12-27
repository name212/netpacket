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
// along with the name of the default interface (preferring IPv4 default over IPv6 default).
func NetInterfaceMap(ctx context.Context) (map[string]*NetInterface, string, error) {
	ifaces, err := NetInterfaces(ctx)
	if err != nil {
		return nil, "", err
	}

	res := make(map[string]*NetInterface, len(ifaces))
	for _, iface := range ifaces {
		if iface == nil {
			continue
		}

		res[iface.Name] = iface
	}

	defaultName := ""
	if def := selectDefaultInterface(ifaces); def != nil {
		defaultName = def.Name
	}

	return res, defaultName, nil
}

// DefaultNetInterface returns the primary network interface carrying the system default route,
// preferring the active IPv4 default interface over IPv6 when both exist on separate devices.
// It returns an error wrapping [ErrNotFound] if no default interface exists.
func DefaultNetInterface(ctx context.Context) (*NetInterface, error) {
	ifaces, err := NetInterfaces(ctx)
	if err != nil {
		return nil, err
	}

	if def := selectDefaultInterface(ifaces); def != nil {
		return def, nil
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

func selectDefaultInterface(ifaces []*NetInterface) *NetInterface {
	var fallbackV6, fallbackAny *NetInterface

	for _, iface := range ifaces {
		if iface == nil {
			continue
		}

		if iface.IsDefaultV4 {
			return iface
		}

		if iface.IsDefaultV6 && fallbackV6 == nil {
			fallbackV6 = iface
		}

		if iface.IsDefault && fallbackAny == nil {
			fallbackAny = iface
		}
	}

	if fallbackV6 != nil {
		return fallbackV6
	}

	return fallbackAny
}
