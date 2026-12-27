// Copyright 2026
// license that can be found in the LICENSE file.

package cert

import "crypto/tls"

// DefaultTLSVersion is the minimum TLS protocol version enforced by default (TLS 1.3).
const (
	DefaultTLSVersion = tls.VersionTLS13
)

// DefaultTLSCurves lists the preferred elliptic curves applied when [tls.Config.CurvePreferences] is empty.
var (
	DefaultTLSCurves = []tls.CurveID{
		tls.X25519,
		tls.CurveP256,
	}
)

// FillTLSConfigDefaults populates MinVersion and CurvePreferences on c if not already set.
func FillTLSConfigDefaults(c *tls.Config, minVer ...uint16) {
	if c == nil {
		return
	}

	if len(minVer) > 0 && minVer[0] > 0 {
		c.MinVersion = minVer[0]
	} else if c.MinVersion <= 0 {
		c.MinVersion = DefaultTLSVersion
	}

	if len(c.CurvePreferences) == 0 {
		c.CurvePreferences = GetDefaultTLSCurves()
	}
}

// GetDefaultTLSCurves returns a defensive copy of [DefaultTLSCurves].
func GetDefaultTLSCurves() []tls.CurveID {
	cpy := make([]tls.CurveID, len(DefaultTLSCurves))
	copy(cpy, DefaultTLSCurves)
	return cpy
}
