// Copyright 2026
// license that can be found in the LICENSE file.

package udp

import (
	"strings"

	"github.com/name212/netpacket/net/packet"
	stringsutils "github.com/name212/netpacket/utils/strings"
)

// Datagram represents a parsed UDP datagram containing its [Header], raw header bytes, and payload.
// Datagram retains subslices referencing the original input buffer.
type Datagram struct {
	header *Header

	headerData []byte
	payload    []byte
}

// ParseDatagram parses the UDP header and extracts the payload subslice from data.
// It returns an error wrapping [netpacket.ErrCannotParseHeader] if data is shorter than 8 bytes.
func ParseDatagram(data []byte) (*Datagram, error) {
	header, err := ParseHeader(data)
	if err != nil {
		return nil, packet.WrapCannotParseHeaderErr(err)
	}

	return &Datagram{
		header:     header,
		headerData: data[:headerLength],
		payload:    extractPayload(data),
	}, nil
}

// GetPayload returns the UDP payload bytes following the 8-byte header.
func (d *Datagram) GetPayload() []byte {
	return d.payload
}

// GetHeader returns the parsed UDP [Header].
func (d *Datagram) GetHeader() *Header {
	return d.header
}

// GetHeaderData returns the raw 8-byte UDP header subslice.
func (d *Datagram) GetHeaderData() []byte {
	return d.headerData
}

// Kind returns [Kind] ("UDP").
func (d *Datagram) Kind() packet.Kind {
	return Kind
}

// GetSourcePort returns the UDP source port as an int.
func (d *Datagram) GetSourcePort() int {
	return d.header.GetSourcePort()
}

// GetDestinationPort returns the UDP destination port as an int.
func (d *Datagram) GetDestinationPort() int {
	return d.header.GetDestinationPort()
}

// String returns a formatted multi-line dump of the UDP datagram header and payload length.
func (d *Datagram) String() string {
	b := strings.Builder{}

	b.WriteString(stringsutils.FmtLn("UDP Datagram:"))
	b.WriteString(stringsutils.FmtLnWithTabPrefix("Header:"))
	b.WriteString(stringsutils.ShiftOnTabs(stringsutils.FmtLn(d.GetHeader().String()), 2))
	b.WriteString(stringsutils.FmtWithTabPrefix("Payload len: %d", len(d.GetPayload())))

	return b.String()
}

// ExtractPayload validates the minimum UDP header length and returns the payload subslice from data.
func ExtractPayload(data []byte) ([]byte, error) {
	if err := isValidDatagram(data); err != nil {
		return nil, err
	}

	return extractPayload(data), nil
}

func extractPayload(data []byte) []byte {
	var payload []byte
	if len(data) > headerLength {
		payload = data[headerLength:]
	}

	return payload
}
