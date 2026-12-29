// Copyright 2026
// license that can be found in the LICENSE file.

package udp

import (
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/name212/netpacket/net/packet"
	stringsutils "github.com/name212/netpacket/utils/strings"
)

// Header represents the decoded 8-byte header of a UDP datagram.
type Header struct {
	// SourcePort is the sender's 16-bit UDP port number.
	SourcePort uint16
	// DestinationPort is the receiver's 16-bit UDP port number.
	DestinationPort uint16
	// Length is the total length in bytes of the UDP header and payload.
	Length uint16
	// Checksum is the 16-bit UDP error-checking checksum.
	Checksum uint16
}

// ParseHeader decodes an 8-byte UDP [Header] from the beginning of data without retaining subslices of data.
// It returns an error wrapping [netpacket.ErrShortData] if data has fewer than 8 bytes.
func ParseHeader(data []byte) (*Header, error) {
	if err := isValidDatagram(data); err != nil {
		return nil, err
	}

	return &Header{
		SourcePort:      binary.BigEndian.Uint16(data[0:2]),
		DestinationPort: binary.BigEndian.Uint16(data[2:4]),
		Length:          binary.BigEndian.Uint16(data[4:6]),
		Checksum:        binary.BigEndian.Uint16(data[6:8]),
	}, nil
}

// GetSourcePort returns the UDP source port as an int.
func (h *Header) GetSourcePort() int {
	return int(h.SourcePort)
}

// GetDestinationPort returns the UDP destination port as an int.
func (h *Header) GetDestinationPort() int {
	return int(h.DestinationPort)
}

// DatagramLen returns the total UDP datagram length declared in the header.
func (h *Header) DatagramLen() int {
	return int(h.Length)
}

// HeaderLen returns the fixed UDP header size in bytes (8).
func (h *Header) HeaderLen() int {
	return headerLength
}

// Kind returns [Kind] ("UDP").
func (h *Header) Kind() packet.Kind {
	return Kind
}

// String returns a multi-line human-readable representation of the UDP header.
func (h *Header) String() string {
	s := strings.Builder{}

	s.WriteString(stringsutils.FmtLn("Source port: %d", h.SourcePort))
	s.WriteString(stringsutils.FmtLn("Destination port: %d", h.DestinationPort))
	s.WriteString(stringsutils.FmtLn("Datagram size: %d", h.Length))
	s.WriteString(fmt.Sprintf("Checksum: %d", h.Checksum)) //nolint:staticcheck

	return s.String()
}
