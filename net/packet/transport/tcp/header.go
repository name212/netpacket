// Copyright 2026
// license that can be found in the LICENSE file.

package tcp

import "github.com/name212/netpacket/net/packet"

// Header represents a TCP header (currently a placeholder stub).
type Header struct{}

// ParseHeader parses a TCP [Header] from data (currently unimplemented; returns an empty [Header]).
func ParseHeader(data []byte) (*Header, error) {
	return &Header{}, nil
}

// HeaderLen returns the TCP header length in bytes (currently returns 0; unimplemented).
func (h *Header) HeaderLen() int {
	// todo need implementation
	return 0
}

// Kind returns [Kind] ("TCP").
func (h *Header) Kind() packet.Kind {
	return Kind
}

// String returns a placeholder string indicating TCP header formatting is not yet implemented.
func (h *Header) String() string {
	// todo need implementation
	return "TCP header: Not implemented yet"
}
