// Copyright 2026
// license that can be found in the LICENSE file.

package tcp

import (
	"errors"

	"github.com/name212/netpacket/net/packet"
)

// Packet represents a TCP packet (currently a placeholder stub).
type Packet struct {
	header *Header

	headerData []byte
	payload    []byte
}

// ParsePacket parses a TCP [Packet] from data (currently unimplemented).
func ParsePacket(data []byte) (*Packet, error) {
	header, err := ParseHeader(data)
	if err != nil {
		return nil, err
	}
	// todo need implement
	return &Packet{
		header:  header,
		payload: nil,
	}, nil
}

// GetPayload returns the TCP payload bytes (currently nil; unimplemented).
func (p *Packet) GetPayload() []byte {
	return p.payload
}

// GetHeader returns the TCP [Header].
func (p *Packet) GetHeader() *Header {
	return p.header
}

// GetHeaderData returns the raw TCP header bytes (currently nil; unimplemented).
func (p *Packet) GetHeaderData() []byte {
	return p.headerData
}

// Kind returns [Kind] ("TCP").
func (p *Packet) Kind() packet.Kind {
	return Kind
}

// GetSourcePort returns the TCP source port (currently returns 0; unimplemented).
func (p *Packet) GetSourcePort() int {
	// todo implement
	return 0
}

// GetDestinationPort returns the TCP destination port (currently returns 0; unimplemented).
func (p *Packet) GetDestinationPort() int {
	// todo implement
	return 0
}

// String returns a placeholder string indicating TCP packet formatting is not yet implemented.
func (p *Packet) String() string {
	// todo implement
	return "TCP Packet:\n\tNot implemented yet"
}

// ExtractPayload extracts the TCP payload from data (currently unimplemented; returns [netpacket.ErrNotImplemented]).
func ExtractPayload(data []byte) ([]byte, error) {
	return nil, packet.WrapNotImplementedErr(errors.New("TCP"))
}
