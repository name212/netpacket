// Copyright 2026
// license that can be found in the LICENSE file.

package device

// NetInterfaceState represents the operational state of a network interface.
type NetInterfaceState uint8

const (
	// NetInterfaceStateUnknown indicates that the interface state cannot be determined.
	NetInterfaceStateUnknown NetInterfaceState = iota
	// NetInterfaceStateUp indicates that the interface is administratively and operationally up.
	NetInterfaceStateUp
	// NetInterfaceStateDown indicates that the interface is down.
	NetInterfaceStateDown
)

// String returns a human-readable representation of the interface state.
func (s NetInterfaceState) String() string {
	switch s {
	case NetInterfaceStateUp:
		return "up"
	case NetInterfaceStateDown:
		return "down"
	default:
		return "unknown"
	}
}
