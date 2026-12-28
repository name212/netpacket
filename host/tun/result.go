// Copyright 2026
// license that can be found in the LICENSE file.

package tun

import (
	"net/netip"

	"github.com/name212/netpacket/host/iface"
)

// CreatedTunNetInterface describes a created or verified TUN/TAP network interface.
type CreatedTunNetInterface struct {
	// DevPath is the character device path used to open the TUN/TAP control descriptor (for example, "/dev/net/tun").
	DevPath string
	// TunIndex is the numeric suffix N of the "tunN" device name used with SSH tunnel flags (for example, `ssh -w N:...`).
	TunIndex int
	// Name is the Linux network interface name (for example, "tun0").
	Name string
	// BindPrefix is the primary local IP address and prefix assigned to the interface.
	BindPrefix netip.Prefix
	// Interface holds the refreshed OS network interface details, if lookup succeeded.
	Interface *iface.NetInterface
}
