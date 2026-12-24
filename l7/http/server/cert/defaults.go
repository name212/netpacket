// Copyright 2026
// license that can be found in the LICENSE file.

package cert

import "crypto/tls"

const (
	DefaultTLSVersion = tls.VersionTLS13
)

var (
	DefaultTLSCurves = []tls.CurveID{
		tls.X25519,
		tls.CurveP256,
	}
)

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

func GetDefaultTLSCurves() []tls.CurveID {
	cpy := make([]tls.CurveID, len(DefaultTLSCurves))
	copy(cpy, DefaultTLSCurves)
	return cpy
}
