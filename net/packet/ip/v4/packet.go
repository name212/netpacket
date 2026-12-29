// Copyright 2026
// license that can be found in the LICENSE file.

package v4

import (
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/name212/netpacket/net/packet"
	"github.com/name212/netpacket/net/packet/transport/tcp"
	"github.com/name212/netpacket/net/packet/transport/udp"
	stringsutils "github.com/name212/netpacket/utils/strings"
)

// ErrNotTransportPacket is returned by [Packet.TransportPacket] when the IPv4 protocol is neither TCP nor UDP.
var ErrNotTransportPacket = errors.New("not transport packet")

// Transport represents a decoded Layer 4 transport packet encapsulated inside an IPv4 packet.
type Transport interface {
	// GetSourcePort returns the transport source port.
	GetSourcePort() int
	// GetDestinationPort returns the transport destination port.
	GetDestinationPort() int
	// GetPayload returns the transport payload bytes.
	GetPayload() []byte
	// Kind returns the transport protocol identifier.
	Kind() packet.Kind
}

// Packet represents a parsed IPv4 packet containing its [Header], raw header bytes, and payload.
// Packet retains subslices referencing the original input slice.
type Packet struct {
	header *Header

	headerData []byte
	payload    []byte
}

// ParsePacket decodes an IPv4 [Packet] from data, validating header fields and total packet length.
// The returned [Packet] retains subslices referencing data.
func ParsePacket(data []byte) (*Packet, error) {
	header, err := ParseHeader(data)
	if err != nil {
		return nil, packet.WrapCannotParseHeaderErr(err)
	}

	totalLen := header.GetTotalLen()

	if totalLen > len(data) {
		return nil, fmt.Errorf("data too short to contain an IPv4 all packet header len %d data len %d", totalLen, len(data))
	}

	return &Packet{
		header:     header,
		headerData: data[:header.HeaderLen()],
		payload:    extractPayload(data, header.HeaderLen()),
	}, nil
}

// GetSourceIP returns the source IPv4 address from the header.
func (p *Packet) GetSourceIP() net.IP {
	return p.GetHeader().GetSourceIP()
}

// GetSourceIPString returns the source IPv4 address as a dotted-decimal string.
func (p *Packet) GetSourceIPString() string {
	return p.GetHeader().GetSourceIPString()
}

// GetDestinationIPString returns the destination IPv4 address as a dotted-decimal string.
func (p *Packet) GetDestinationIPString() string {
	return p.GetHeader().GetDestinationIPString()
}

// GetDestinationIP returns the destination IPv4 address from the header.
func (p *Packet) GetDestinationIP() net.IP {
	return p.GetHeader().GetDestinationIP()
}

// GetTTL returns the packet Time to Live value.
func (p *Packet) GetTTL() int {
	return p.GetHeader().GetTTL()
}

// GetProtocol returns the upper-layer [Protocol] number.
func (p *Packet) GetProtocol() Protocol {
	return p.GetHeader().GetProtocol()
}

// GetPayload returns the IPv4 payload bytes following the header.
func (p *Packet) GetPayload() []byte {
	return p.payload
}

// GetHeader returns the parsed IPv4 [Header].
func (p *Packet) GetHeader() *Header {
	return p.header
}

// GetHeaderData returns the raw IPv4 header subslice.
func (p *Packet) GetHeaderData() []byte {
	return p.headerData
}

// Kind returns [Kind] ("IPv4").
func (p *Packet) Kind() packet.Kind {
	return Kind
}

// IsTransport reports whether the packet encapsulates a TCP or UDP payload.
func (p *Packet) IsTransport() bool {
	proto := p.GetHeader().GetProtocol()
	return proto == ProtocolTCP || proto == ProtocolUDP
}

// TransportPacket decodes the IPv4 payload into a [Transport] ([udp.Datagram] or [tcp.Packet]).
// It returns [ErrNotTransportPacket] for other protocols or an error wrapping [netpacket.ErrEmptyPayload] if payload is empty.
func (p *Packet) TransportPacket() (Transport, error) {
	payload := p.GetPayload()
	if len(payload) == 0 {
		return nil, packet.WrapShortDataErr(packet.ErrEmptyPayload)
	}

	header := p.GetHeader()

	var inner Transport
	var err error

	switch header.GetProtocol() {
	case ProtocolTCP:
		inner, err = tcp.ParsePacket(payload)
	case ProtocolUDP:
		inner, err = udp.ParseDatagram(payload)
	default:
		return nil, fmt.Errorf("%w %s", ErrNotTransportPacket, header.ProtocolString())
	}

	if err != nil {
		return nil, err
	}

	return inner, nil
}

// String returns a formatted multi-line dump of the IPv4 packet.
func (p *Packet) String() string {
	b := strings.Builder{}

	b.WriteString(stringsutils.FmtLn("IPv4 Packet:"))
	b.WriteString(stringsutils.FmtLnWithTabPrefix("Header:"))
	b.WriteString(stringsutils.ShiftOnTabs(stringsutils.FmtLn(p.GetHeader().String()), 2))
	b.WriteString(stringsutils.FmtLnWithTabPrefix("Is transport: %v", p.IsTransport()))
	b.WriteString(stringsutils.FmtWithTabPrefix("Payload len: %d", len(p.GetPayload())))

	return b.String()
}

// ToUDP type-asserts t to [*udp.Datagram].
// It panics if t is not a [*udp.Datagram]; verify t.Kind() == [udp.Kind] before calling.
func ToUDP(t Transport) *udp.Datagram {
	return t.(*udp.Datagram)
}

// ToTCP type-asserts t to [*tcp.Packet].
// It panics if t is not a [*tcp.Packet]; verify t.Kind() == [tcp.Kind] before calling.
func ToTCP(t Transport) *tcp.Packet {
	return t.(*tcp.Packet)
}

// ExtractPayload validates the minimum IPv4 header length and returns the payload subslice from data.
func ExtractPayload(data []byte) ([]byte, error) {
	if err := isValidPacket(data); err != nil {
		return nil, err
	}

	headerLenWords := extractHeaderWordsLen(data)

	return extractPayload(data, headerLen(headerLenWords)), nil
}

func extractPayload(data []byte, headerLengthBytes int) []byte {
	var payload []byte
	if len(data) > headerLengthBytes {
		payload = data[headerLengthBytes:]
	}

	return payload
}
