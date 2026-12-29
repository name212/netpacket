// Copyright 2026
// license that can be found in the LICENSE file.

package v4

import (
	"encoding/binary"
	"fmt"
	"net"
	"strings"

	"github.com/name212/netpacket/net/packet"
	stringsutils "github.com/name212/netpacket/utils/strings"
)

// Protocol identifies an IPv4 upper-layer protocol number (IANA assigned).
type Protocol uint8

// 1	Internet Control Message Protocol	ICMP
// 2	Internet Group Management Protocol	IGMP
// 6	Transmission Control Protocol	TCP
// 17	User Datagram Protocol	UDP
// 41	IPv6 encapsulation	ENCAP
// 89	Open Shortest Path First	OSPF
// 132	Stream Control Transmission Protocol	SCTP
// Standard IPv4 protocol numbers.
const (
	// ProtocolICMP is Internet Control Message Protocol (1).
	ProtocolICMP Protocol = 1
	// ProtocolIGMP is Internet Group Management Protocol (2).
	ProtocolIGMP Protocol = 2
	// ProtocolTCP is Transmission Control Protocol (6).
	ProtocolTCP Protocol = 6
	// ProtocolUDP is User Datagram Protocol (17).
	ProtocolUDP Protocol = 17
	// ProtocolENCAP is IPv6 encapsulation (41).
	ProtocolENCAP Protocol = 41
	// ProtocolOSPF is Open Shortest Path First (89).
	ProtocolOSPF Protocol = 89
	// ProtocolSCTP is Stream Control Transmission Protocol (132).
	ProtocolSCTP Protocol = 132
)

var protocolsMap = map[Protocol]string{
	ProtocolICMP:  "ICMP",
	ProtocolIGMP:  "IGMP",
	ProtocolTCP:   "TCP",
	ProtocolUDP:   "UDP",
	ProtocolENCAP: "ENCAP",
	ProtocolOSPF:  "OSPF",
	ProtocolSCTP:  "SCTP",
}

// Header represents a decoded IPv4 packet header (20 to 60 bytes).
type Header struct {
	// Version is the 4-bit IP version field (must be 4).
	Version uint8
	// IHL is the Internet Header Length in 32-bit words (5 to 15).
	IHL uint8
	// ToS is the 8-bit Type of Service (DSCP/ECN) field.
	ToS uint8
	// TotalLength is the total IPv4 packet length in bytes, including header and payload.
	TotalLength uint16
	// Identification is the 16-bit fragment identification value.
	Identification uint16
	// Flags contains the raw 3-bit IPv4 fragmentation flags.
	Flags uint8
	// FragmentOffset is the 13-bit fragment offset in 8-byte blocks.
	FragmentOffset uint16
	// TTL is the 8-bit Time to Live hop limit.
	TTL uint8
	// Protocol is the raw 8-bit upper-layer protocol number.
	Protocol uint8
	// Checksum is the 16-bit IPv4 header checksum.
	Checksum uint16
	// SourceIP is the 4-byte source IPv4 address.
	SourceIP net.IP
	// DestinationIP is the 4-byte destination IPv4 address.
	DestinationIP net.IP
	// Options holds the raw IPv4 header option bytes when IHL > 5, or nil otherwise.
	Options []byte

	flags Flags
}

// Flags represents the decoded 3-bit IPv4 control flags.
type Flags struct {
	// IsEvil is the reserved evil bit (RFC 3514); must be false in valid packets.
	IsEvil bool
	// DontFragment indicates that fragmentation of the packet is prohibited (DF).
	DontFragment bool
	// MoreFragments indicates that additional fragments follow this packet (MF).
	MoreFragments bool
}

// ParseHeader decodes and validates an IPv4 [Header] from data.
// SourceIP, DestinationIP, and Options are subslices referencing data.
// It returns an error if data is shorter than 20 bytes or header fields are invalid.
func ParseHeader(data []byte) (*Header, error) {
	if err := isValidPacket(data); err != nil {
		return nil, err
	}

	header := &Header{
		Version:        data[0] >> 4,
		IHL:            extractHeaderWordsLen(data),
		ToS:            data[1],
		TotalLength:    binary.BigEndian.Uint16(data[2:4]),
		Identification: binary.BigEndian.Uint16(data[4:6]),
		Flags:          data[6] >> 5,
		FragmentOffset: binary.BigEndian.Uint16(data[6:8]) & 0x1FFF,
		TTL:            data[8],
		Protocol:       data[9],
		Checksum:       binary.BigEndian.Uint16(data[10:12]),
		SourceIP:       net.IP(data[12:16]),
		DestinationIP:  net.IP(data[16:20]),
	}

	if !header.IsValidVersion() {
		return nil, fmt.Errorf("invalid version %d", header.Version)
	}

	headerLengthBytes := header.HeaderLen()

	if header.TotalLength < minHeaderLength {
		return nil, fmt.Errorf("invalid (too small) IP total length (%d < %d)", header.TotalLength, minHeaderLength)
	}

	if headerLengthBytes < minHeaderLength {
		return nil, fmt.Errorf("invalid (too small) IP header length (%d < %d)", headerLengthBytes, minHeaderLength)
	}

	if headerLengthBytes > header.GetTotalLen() {
		return nil, fmt.Errorf("invalid IP header length > IP length (%d > %d)", headerLengthBytes, header.TotalLength)
	}

	flags := parseFlags(header.Flags)

	if flags.IsEvil {
		return nil, fmt.Errorf("invalid IP header flags first bit set to 1")
	}

	header.flags = flags

	if headerLengthBytes > 20 && len(data) >= headerLengthBytes {
		header.Options = data[20:headerLengthBytes]
	} else {
		header.Options = nil
	}

	return header, nil
}

// IsValidVersion reports whether h.Version equals 4.
func (h *Header) IsValidVersion() bool {
	return h.Version == 4
}

// GetSourceIPString returns the dotted-decimal string representation of SourceIP.
func (h *Header) GetSourceIPString() string {
	return h.SourceIP.String()
}

// GetSourceIP returns the source IPv4 address.
func (h *Header) GetSourceIP() net.IP {
	return h.SourceIP
}

// GetDestinationIPString returns the dotted-decimal string representation of DestinationIP.
func (h *Header) GetDestinationIPString() string {
	return h.DestinationIP.String()
}

// GetDestinationIP returns the destination IPv4 address.
func (h *Header) GetDestinationIP() net.IP {
	return h.DestinationIP
}

// GetTotalLen returns TotalLength as an int.
func (h *Header) GetTotalLen() int {
	return int(h.TotalLength)
}

// GetTTL returns TTL as an int.
func (h *Header) GetTTL() int {
	return int(h.TTL)
}

// GetProtocol returns Protocol typed as [Protocol].
func (h *Header) GetProtocol() Protocol {
	return Protocol(h.Protocol)
}

// GetFlags returns the parsed [Flags] structure.
func (h *Header) GetFlags() Flags {
	return h.flags
}

// ProtocolString returns the short uppercase name of the protocol (for example, "TCP" or "Unknown").
func (h *Header) ProtocolString() string {
	str, ok := protocolsMap[Protocol(h.Protocol)]
	if ok {
		return str
	}

	return "Unknown"
}

// HeaderLen returns the IPv4 header length in bytes (IHL * 4).
func (h *Header) HeaderLen() int {
	return headerLen(h.IHL)
}

// Kind returns [Kind] ("IPv4").
func (h *Header) Kind() packet.Kind {
	return Kind
}

// String returns a multi-line human-readable representation of the IPv4 header.
func (h *Header) String() string {
	s := strings.Builder{}

	flags := h.GetFlags()

	s.WriteString(stringsutils.FmtLn("Source: %s", h.SourceIP.String()))
	s.WriteString(stringsutils.FmtLn("Destination: %s", h.DestinationIP.String()))
	s.WriteString(stringsutils.FmtLn("Protocol: %s", h.ProtocolString()))
	s.WriteString(stringsutils.FmtLn("TTL: %d", h.TTL))
	s.WriteString(stringsutils.FmtLn("Header Size: %d", h.HeaderLen()))
	s.WriteString(stringsutils.FmtLn("Packet Size: %d", h.TotalLength))
	s.WriteString(stringsutils.FmtLn("Flags:"))
	s.WriteString(stringsutils.FmtLnWithTabPrefix("Don't Fragment: %v", flags.DontFragment))
	s.WriteString(stringsutils.FmtLnWithTabPrefix("More Fragments: %v", flags.MoreFragments))
	h.writeOptions(&s)
	s.WriteString(fmt.Sprintf("Checksum: %d", h.Checksum)) //nolint:staticcheck

	return s.String()
}

// ParseOptions decodes h.Options into a slice of [Option] entries.
func (h *Header) ParseOptions() ([]Option, error) {
	return parseOptions(h.Options)
}

func (h *Header) writeOptions(s *strings.Builder) {
	if h.Options == nil {
		s.WriteString(stringsutils.FmtLn("No options set"))
		return
	}

	opts, err := h.ParseOptions()
	if err != nil {
		s.WriteString(stringsutils.FmtLn("Cannot parse options: %v", err))
		return
	}

	s.WriteString(stringsutils.FmtLn("Options:"))

	optsStringsSlice := make([]string, 0, len(opts))

	for _, opt := range opts {
		optsStringsSlice = append(optsStringsSlice, opt.String())
	}

	optsStr := strings.Join(optsStringsSlice, "\n")

	s.WriteString(stringsutils.ShiftOnTabs(stringsutils.FmtLn(optsStr), 1))
}

func headerLen(words uint8) int {
	return int(words) * 4
}

func extractHeaderWordsLen(data []byte) uint8 {
	return data[0] & 0x0F
}

const bitSet = 1

func parseFlags(f uint8) Flags {
	evil := (f >> 0) == bitSet
	df := (f >> 1) == bitSet
	mf := (f >> 2) == bitSet

	return Flags{
		IsEvil:        evil,
		DontFragment:  df,
		MoreFragments: mf,
	}
}
