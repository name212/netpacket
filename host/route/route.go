// Copyright 2026
// license that can be found in the LICENSE file.

package route

import (
	"context"
	"fmt"
	"net/netip"
)

// Route describes a single IPv4 or IPv6 unicast routing table entry.
type Route struct {
	// Dst is the destination CIDR prefix (for example, "10.0.0.0/8" or "0.0.0.0/0").
	Dst netip.Prefix
	// Gw is the optional next-hop gateway IP address.
	Gw netip.Addr
	// Src is the optional preferred source IP address (RTA_PREFSRC).
	Src netip.Addr
	// OutIface is the output network interface name (used if OutIfaceIndex <= 0).
	OutIface string
	// OutIfaceIndex is the OS interface index (ifIndex); takes precedence over OutIface when > 0.
	OutIfaceIndex int
	// Priority is the route metric (RTA_PRIORITY); 0 uses the kernel default.
	Priority int
	// Table is the routing table ID (0 defaults to RT_TABLE_MAIN = 254).
	Table int
}

// Validate checks that r specifies a valid destination prefix and consistent address families.
func (r Route) Validate() error {
	if !r.Dst.IsValid() {
		return fmt.Errorf("%w: destination prefix is invalid", ErrInvalidRoute)
	}

	dstIs6 := r.Dst.Addr().Is6()

	if r.Gw.IsValid() && r.Gw.Is6() != dstIs6 {
		return fmt.Errorf("%w: gateway family does not match destination %s", ErrInvalidRoute, r.Dst)
	}

	if r.Src.IsValid() && r.Src.Is6() != dstIs6 {
		return fmt.Errorf("%w: source family does not match destination %s", ErrInvalidRoute, r.Dst)
	}

	if !r.Gw.IsValid() && r.OutIface == "" && r.OutIfaceIndex <= 0 {
		return fmt.Errorf("%w: either gateway or output interface must be specified", ErrInvalidRoute)
	}

	if r.Priority < 0 {
		return fmt.Errorf("%w: priority must be >= 0", ErrInvalidRoute)
	}

	if r.Table < 0 {
		return fmt.Errorf("%w: table must be >= 0", ErrInvalidRoute)
	}

	return nil
}

type routeProvider interface {
	add(ctx context.Context, r Route, replace bool) error
	del(ctx context.Context, r Route) error
	exists(ctx context.Context, r Route) (bool, error)
	defaultIfIndex(ctx context.Context, isV6 bool, isIfaceUp func(ifIndex int) bool) (int, error)
}

// AddRoute inserts r into the system routing table, failing if an identical route already exists.
func AddRoute(ctx context.Context, r Route) error {
	if err := r.Validate(); err != nil {
		return err
	}

	ctx = normalizeCtx(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}

	p, err := newOSRouteProvider()
	if err != nil {
		return err
	}

	return p.add(ctx, r, false)
}

// ReplaceRoute inserts or updates r in the system routing table (idempotent).
func ReplaceRoute(ctx context.Context, r Route) error {
	if err := r.Validate(); err != nil {
		return err
	}

	ctx = normalizeCtx(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}

	p, err := newOSRouteProvider()
	if err != nil {
		return err
	}

	return p.add(ctx, r, true)
}

// DeleteRoute removes r from the system routing table.
// It returns nil if the route does not exist.
func DeleteRoute(ctx context.Context, r Route) error {
	if err := r.Validate(); err != nil {
		return err
	}

	ctx = normalizeCtx(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}

	p, err := newOSRouteProvider()
	if err != nil {
		return err
	}

	return p.del(ctx, r)
}

// HasRoute reports whether a matching route entry currently exists in the system routing table.
func HasRoute(ctx context.Context, r Route) (bool, error) {
	if err := r.Validate(); err != nil {
		return false, err
	}

	ctx = normalizeCtx(ctx)
	if err := ctx.Err(); err != nil {
		return false, err
	}

	p, err := newOSRouteProvider()
	if err != nil {
		return false, err
	}

	return p.exists(ctx, r)
}

// DefaultRouteIfIndex returns the active output interface index (ifIndex) for the IPv4 or IPv6 default route.
// The isIfaceUp predicate filters candidate output interfaces; if nil, any positive interface index is accepted.
// It returns 0 if no active default route exists.
func DefaultRouteIfIndex(ctx context.Context, isV6 bool, isIfaceUp func(ifIndex int) bool) (int, error) {
	ctx = normalizeCtx(ctx)
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	p, err := newOSRouteProvider()
	if err != nil {
		return 0, err
	}

	return p.defaultIfIndex(ctx, isV6, isIfaceUp)
}

func normalizeCtx(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
