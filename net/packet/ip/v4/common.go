// Copyright 2026
// license that can be found in the LICENSE file.

package v4

import (
	"fmt"

	"github.com/name212/netpacket/net/packet"
)

const (
	minHeaderLength = 20

	// Kind is the protocol identifier for IPv4 packets.
	Kind packet.Kind = "IPv4"
)

func isValidPacket(data []byte) error {
	if len(data) < minHeaderLength {
		return packet.WrapShortDataErr(fmt.Errorf("IPv4 packet"))
	}

	return nil
}
