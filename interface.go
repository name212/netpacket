// Copyright 2026
// license that can be found in the LICENSE file.

package netpacket

import "fmt"

type (
	// PayloadExtractor extracts the payload subslice from raw packet bytes without allocating a full packet structure.
	// Implementations typically return a subslice backed by the input slice.
	PayloadExtractor func([]byte) ([]byte, error)

	// Kind identifies a network or transport protocol (for example, "IPv4", "UDP", or "TCP").
	Kind string
)

// Kinder reports the protocol [Kind] of a header or packet.
type Kinder interface {
	// Kind returns the protocol identifier.
	Kind() Kind
}

// Header represents a decoded protocol header capable of formatting itself and reporting its byte length.
type Header interface {
	fmt.Stringer
	Kinder

	// HeaderLen returns the length of the protocol header in bytes.
	HeaderLen() int
}

// Packet represents a decoded protocol packet consisting of a typed [Header] and a payload byte slice.
type Packet[T Header] interface {
	fmt.Stringer
	Kinder

	// GetHeader returns a pointer to the parsed protocol header.
	GetHeader() *T

	// GetHeaderData returns the raw header bytes of the packet.
	GetHeaderData() []byte

	// GetPayload returns the payload bytes following the protocol header.
	GetPayload() []byte
}
