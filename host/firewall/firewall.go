// Copyright 2026
// license that can be found in the LICENSE file.

package firewall

import (
	"context"
	"fmt"
	"io"
	"regexp"
)

// DefaultTableName is the default nftables inet table managed by this package.
const DefaultTableName = "netpacket"

// DefaultNFTBin is the default nftables userspace binary name resolved via PATH.
const DefaultNFTBin = "nft"

var validIdentifierRegex = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,63}$`)

// IPFamily identifies the IP address family of an IP set or firewall rule.
type IPFamily uint8

const (
	// IPFamilyUnknown indicates an unset or invalid IP address family.
	IPFamilyUnknown IPFamily = iota
	// IPFamilyV4 selects IPv4 addresses and CIDR prefixes (nftables ipv4_addr).
	IPFamilyV4
	// IPFamilyV6 selects IPv6 addresses and CIDR prefixes (nftables ipv6_addr).
	IPFamilyV6
)

// String returns the nftables set element type corresponding to f.
func (f IPFamily) String() string {
	switch f {
	case IPFamilyV4:
		return "ipv4_addr"
	case IPFamilyV6:
		return "ipv6_addr"
	default:
		return "unknown"
	}
}

// IsValid reports whether f is [IPFamilyV4] or [IPFamilyV6].
func (f IPFamily) IsValid() bool {
	return f == IPFamilyV4 || f == IPFamilyV6
}

// RuleAction defines the verdict or packet modification applied when a rule matches.
type RuleAction uint8

const (
	// ActionUnknown indicates an unset or invalid rule action.
	ActionUnknown RuleAction = iota
	// ActionMark assigns an fwmark (meta mark set <FWMark>) for policy-based routing to a target interface.
	ActionMark
	// ActionDrop silently discards matching packets.
	ActionDrop
)

// String returns a human-readable name for the rule action.
func (a RuleAction) String() string {
	switch a {
	case ActionMark:
		return "mark"
	case ActionDrop:
		return "drop"
	default:
		return "unknown"
	}
}

// Direction specifies which traffic hooks a firewall rule applies to.
type Direction uint8

const (
	// DirectionDefault uses the rule's natural default direction
	// (egress/output for destination routing rules, ingress/input+prerouting for source rules).
	DirectionDefault Direction = iota
	// DirectionIngress applies the rule to incoming and forwarded traffic (prerouting / input hooks).
	DirectionIngress
	// DirectionEgress applies the rule to locally originated outgoing traffic (output hook).
	DirectionEgress
	// DirectionBoth applies the rule to both ingress and egress traffic paths.
	DirectionBoth
)

// String returns a human-readable representation of d.
func (d Direction) String() string {
	switch d {
	case DirectionDefault:
		return "default"
	case DirectionIngress:
		return "ingress"
	case DirectionEgress:
		return "egress"
	case DirectionBoth:
		return "both"
	default:
		return "unknown"
	}
}

// DestRule describes a firewall rule matching packet destination addresses against an IP set
// and applying an fwmark for policy-based routing toward a target network interface.
// Unmatched packets continue through normal default routing.
type DestRule struct {
	// Name is the unique identifier for this rule used for idempotent updates and [Firewall.DeleteRule].
	Name string
	// SetName is the name of the IP set containing destination addresses or CIDR prefixes.
	SetName string
	// Family specifies whether the rule matches IPv4 ([IPFamilyV4]) or IPv6 ([IPFamilyV6]) packets.
	Family IPFamily
	// FWMark is the non-zero packet mark assigned via `meta mark set` for policy routing lookup.
	FWMark uint32
	// Direction selects the traffic path (defaults to [DirectionEgress] when [DirectionDefault]).
	Direction Direction
}

// Validate verifies that all required fields of r are properly populated and safe for nftables rendering.
func (r DestRule) Validate() error {
	if err := validateIdentifier("rule name", r.Name); err != nil {
		return err
	}

	if err := validateIdentifier("set name", r.SetName); err != nil {
		return err
	}

	if !r.Family.IsValid() {
		return fmt.Errorf("%w: invalid IP family %d", ErrInvalidConfig, r.Family)
	}

	if r.FWMark == 0 {
		return fmt.Errorf("%w: fwmark must be non-zero for destination route rule '%s'", ErrInvalidConfig, r.Name)
	}

	switch r.Direction {
	case DirectionDefault, DirectionIngress, DirectionEgress, DirectionBoth:
	default:
		return fmt.Errorf("%w: invalid direction %d", ErrInvalidConfig, r.Direction)
	}

	return nil
}

// EffectiveDirection returns d resolved with [DirectionEgress] as the default for destination rules.
func (r DestRule) EffectiveDirection() Direction {
	if r.Direction == DirectionDefault {
		return DirectionEgress
	}

	return r.Direction
}

// SrcRule describes a firewall rule matching packet source addresses against an IP set
// and either dropping matching packets ([ActionDrop]) or marking them ([ActionMark]) for policy routing.
// Unmatched packets continue through normal default processing.
type SrcRule struct {
	// Name is the unique identifier for this rule used for idempotent updates and [Firewall.DeleteRule].
	Name string
	// SetName is the name of the IP set containing source addresses or CIDR prefixes.
	SetName string
	// Family specifies whether the rule matches IPv4 ([IPFamilyV4]) or IPv6 ([IPFamilyV6]) packets.
	Family IPFamily
	// Action selects either [ActionMark] or [ActionDrop].
	Action RuleAction
	// FWMark is the non-zero packet mark assigned when Action is [ActionMark]; ignored for [ActionDrop].
	FWMark uint32
	// Direction selects the traffic path (defaults to [DirectionIngress] when [DirectionDefault]).
	Direction Direction
}

// Validate verifies that all required fields of r are properly populated and safe for nftables rendering.
func (r SrcRule) Validate() error {
	if err := validateIdentifier("rule name", r.Name); err != nil {
		return err
	}

	if err := validateIdentifier("set name", r.SetName); err != nil {
		return err
	}

	if !r.Family.IsValid() {
		return fmt.Errorf("%w: invalid IP family %d", ErrInvalidConfig, r.Family)
	}

	switch r.Action {
	case ActionMark:
		if r.FWMark == 0 {
			return fmt.Errorf("%w: fwmark must be non-zero when action is mark for rule '%s'", ErrInvalidConfig, r.Name)
		}
	case ActionDrop:
	default:
		return fmt.Errorf("%w: unsupported action %d for source rule '%s'", ErrInvalidConfig, r.Action, r.Name)
	}

	switch r.Direction {
	case DirectionDefault, DirectionIngress, DirectionEgress, DirectionBoth:
	default:
		return fmt.Errorf("%w: invalid direction %d", ErrInvalidConfig, r.Direction)
	}

	return nil
}

// EffectiveDirection returns d resolved with [DirectionIngress] as the default for source rules.
func (r SrcRule) EffectiveDirection() Direction {
	if r.Direction == DirectionDefault {
		return DirectionIngress
	}

	return r.Direction
}

// Firewall manages IP sets and packet marking/filtering rules on the host firewall.
type Firewall interface {
	// UpsertIPSet parses CIDR/IP elements in `elements = { ... }` format from r and atomically
	// creates or replaces the named IP set in the firewall.
	UpsertIPSet(ctx context.Context, name string, family IPFamily, r io.Reader) error

	// DeleteIPSet removes the named IP set from the firewall.
	// It returns nil if the IP set does not exist.
	DeleteIPSet(ctx context.Context, name string) error

	// SetDestRule creates or atomically updates a destination-based policy routing mark rule.
	SetDestRule(ctx context.Context, rule DestRule) error

	// SetSrcRule creates or atomically updates a source-based drop or policy routing mark rule.
	SetSrcRule(ctx context.Context, rule SrcRule) error

	// DeleteRule removes the named firewall rule.
	// It returns nil if the rule does not exist.
	DeleteRule(ctx context.Context, name string) error
}

// NewRuntimeFirewall creates a non-persistent [Firewall] implementation that applies changes
// directly to the active kernel nftables ruleset without writing configuration files to disk.
func NewRuntimeFirewall(opts ...FirewallOpt) (Firewall, error) {
	norm, err := normalizeOpts("", opts)
	if err != nil {
		return nil, err
	}

	return newOSRuntimeFirewall(norm)
}

// NewPersistentFirewall creates a persistent [Firewall] implementation that writes declarative
// nftables configuration files under persistDir and applies them atomically to the active kernel ruleset.
func NewPersistentFirewall(persistDir string, opts ...FirewallOpt) (Firewall, error) {
	if persistDir == "" {
		return nil, fmt.Errorf("%w: persist directory must not be empty", ErrInvalidConfig)
	}

	norm, err := normalizeOpts(persistDir, opts)
	if err != nil {
		return nil, err
	}

	return newOSPersistentFirewall(norm)
}

func validateIdentifier(kind, val string) error {
	if !validIdentifierRegex.MatchString(val) {
		return fmt.Errorf("%w: invalid %s '%s' (must match %s)", ErrInvalidConfig, kind, val, validIdentifierRegex.String())
	}

	return nil
}

func normalizeCtx(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}

	return ctx
}
