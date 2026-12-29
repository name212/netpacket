// Copyright 2026
// license that can be found in the LICENSE file.

package udp

import (
	"errors"

	"github.com/name212/netpacket/net/packet"
)

const (
	headerLength = 8

	// Kind is the protocol identifier for UDP packets.
	Kind packet.Kind = "UDP"
)

func isValidDatagram(data []byte) error {
	if len(data) < headerLength {
		return packet.WrapShortDataErr(errors.New("UDP datagram"))
	}

	return nil
}
