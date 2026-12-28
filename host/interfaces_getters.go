// Copyright 2026
// license that can be found in the LICENSE file.

package host

import (
	"context"
	"fmt"

	"github.com/name212/netpacket/host/iface"
)

type provider interface {
	interfaces(ctx context.Context) ([]*iface.NetInterface, error)
}

type interfaceByNameProvider interface {
	interfaceByName(ctx context.Context, name string) (*iface.NetInterface, error)
}

// NetInterfaces discovers and returns all network interfaces present in the system.
func NetInterfaces(ctx context.Context) ([]*iface.NetInterface, error) {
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

// FindNetInterfaceByName returns the network interface matching name (primary name or alias).
// It uses a fast OS-specific lookup when supported, falling back to full interface enumeration.
// It returns an error wrapping [ErrNotFound] if no matching interface exists.
func FindNetInterfaceByName(ctx context.Context, name string) (*iface.NetInterface, error) {
	if name == "" {
		return nil, fmt.Errorf("interface name is empty: %w", ErrNotFound)
	}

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

	if fast, ok := p.(interfaceByNameProvider); ok {
		iface, err := fast.interfaceByName(ctx, name)
		if err == nil && iface != nil {
			return iface, nil
		}
	}

	ifaces, err := p.interfaces(ctx)
	if err != nil {
		return nil, err
	}

	for _, iface := range ifaces {
		if iface != nil && iface.AsName(name) {
			return iface, nil
		}
	}

	return nil, fmt.Errorf("interface '%s': %w", name, ErrNotFound)
}

// NetInterfaceMap returns all system network interfaces keyed by [NetInterface.Name],
// along with the name of the default interface (preferring IPv4 default over IPv6 default).
func NetInterfaceMap(ctx context.Context) (map[string]*iface.NetInterface, string, error) {
	ifaces, err := NetInterfaces(ctx)
	if err != nil {
		return nil, "", err
	}

	res := make(map[string]*iface.NetInterface, len(ifaces))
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
func DefaultNetInterface(ctx context.Context) (*iface.NetInterface, error) {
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
func LoopbackNetNetInterface(ctx context.Context) (*iface.NetInterface, error) {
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

func selectDefaultInterface(ifaces []*iface.NetInterface) *iface.NetInterface {
	var fallbackV6, fallbackAny *iface.NetInterface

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
