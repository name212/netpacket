// Copyright 2026
// license that can be found in the LICENSE file.

// Package firewall provides runtime and persistent host firewall management for Linux nftables,
// supporting atomic IPv4/IPv6 IP set updates from declarative `elements = { ... }` inputs as well as
// destination- and source-based packet marking (for policy routing) and drop rules.
package firewall
