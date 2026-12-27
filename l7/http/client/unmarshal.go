// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"encoding/json"
	"fmt"

	"github.com/name212/netpacket/l7/http/content"
)

// Sentinel error and default registry used for content-type-based response decoding.
var (
	// ErrUnmarshalerNotFound is returned when no [Unmarshaler] is registered for a response's [content.ContentType].
	ErrUnmarshalerNotFound = fmt.Errorf("unmarshaler not found")

	defaultUnmarshalerConsumer = NewUnmarshalerConsumer(json.Unmarshal)
)

// Unmarshaler decodes raw response bytes into the value pointed to by v.
type Unmarshaler func([]byte, any) error

// UnmarshalerConsumer maps [content.ContentType] values to [Unmarshaler] functions.
type UnmarshalerConsumer struct {
	m map[content.ContentType]Unmarshaler
}

// SetDefaultUnmarshalerConsumer replaces the package-default [UnmarshalerConsumer] used by [ResponseBody.ReadAs].
func SetDefaultUnmarshalerConsumer(c *UnmarshalerConsumer) {
	if c != nil {
		defaultUnmarshalerConsumer = c
	}
}

// NewUnmarshalerConsumer creates an [UnmarshalerConsumer] pre-registered for JSON and optional text unmarshalers.
func NewUnmarshalerConsumer(textUnmarshaler ...Unmarshaler) *UnmarshalerConsumer {
	r := &UnmarshalerConsumer{
		m: make(map[content.ContentType]Unmarshaler),
	}

	var txt Unmarshaler

	if len(textUnmarshaler) > 0 && textUnmarshaler[0] != nil {
		txt = textUnmarshaler[0]
	}

	r.Add(content.TypeText, txt)
	r.Add(content.TypeNo, txt)
	r.Add(content.TypeJSON, json.Unmarshal)

	return r
}

// Add registers unmarshaler f for content type ct and returns c.
func (c *UnmarshalerConsumer) Add(ct content.ContentType, f Unmarshaler) *UnmarshalerConsumer {
	if f != nil {
		c.m[ct] = f
	}

	return c
}

func (c *UnmarshalerConsumer) get(ct content.ContentType) (Unmarshaler, error) {
	f, ok := c.m[ct]
	if !ok {
		return nil, fmt.Errorf("content type '%s' %w", ct, ErrUnmarshalerNotFound)
	}
	return f, nil
}
