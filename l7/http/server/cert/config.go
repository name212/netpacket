// Copyright 2026
// license that can be found in the LICENSE file.

package cert

import (
	"context"
	"crypto/tls"
	"log/slog"
	"time"
)

// TLSConfigGetter supplies a [tls.Config] and manages optional background certificate reloading.
type TLSConfigGetter interface {
	// GetTLSConfig returns the active TLS configuration, or nil if TLS is disabled.
	GetTLSConfig() *tls.Config
	// WithLogger attaches a logger for TLS reload diagnostics.
	WithLogger(*slog.Logger)
	// StartReloader starts any background certificate refresh workers bound to ctx.
	StartReloader(ctx context.Context)
}

// DirectTLSConfigGetter wraps a static [tls.Config] with default TLS settings applied.
type DirectTLSConfigGetter struct {
	conf *tls.Config
}

// NewDirectTLSConfigGetter clones c (if non-nil), applies [FillTLSConfigDefaults], and wraps it in a [DirectTLSConfigGetter].
func NewDirectTLSConfigGetter(c *tls.Config) *DirectTLSConfigGetter {
	if c != nil {
		c = c.Clone()
		FillTLSConfigDefaults(c)
	}

	return &DirectTLSConfigGetter{
		conf: c,
	}
}

// GetTLSConfig returns the wrapped [tls.Config].
func (c *DirectTLSConfigGetter) GetTLSConfig() *tls.Config {
	return c.conf
}

// WithLogger is a no-op for static TLS configurations.
func (c *DirectTLSConfigGetter) WithLogger(*slog.Logger) {}

// StartReloader is a no-op for static TLS configurations.
func (c *DirectTLSConfigGetter) StartReloader(ctx context.Context) {}

// FileTLSConfigGetter provides a [tls.Config] backed by a [FileCertReloader] for automatic certificate rotation.
type FileTLSConfigGetter struct {
	conf       *tls.Config
	certGetter *FileCertReloader
}

// NewFileTLSConfigGetter loads certPath and keyPath and configures periodic reloading if reloadDur is positive.
func NewFileTLSConfigGetter(certPath string, keyPath string, reloadDur ...time.Duration) (*FileTLSConfigGetter, error) {
	var d time.Duration
	if len(reloadDur) > 0 && reloadDur[0] > 0 {
		d = reloadDur[0]
	}

	certGetter, err := NewFileCertReloader(certPath, keyPath, d)
	if err != nil {
		return nil, err
	}

	cfg := &tls.Config{
		GetCertificate: certGetter.GetCertificate,
	}

	FillTLSConfigDefaults(cfg, DefaultTLSVersion)

	return &FileTLSConfigGetter{
		conf:       cfg,
		certGetter: certGetter,
	}, nil
}

// GetTLSConfig returns the [tls.Config] configured with [FileCertReloader.GetCertificate].
func (c *FileTLSConfigGetter) GetTLSConfig() *tls.Config {
	return c.conf
}

// WithLogger attaches l to the underlying [FileCertReloader].
func (c *FileTLSConfigGetter) WithLogger(l *slog.Logger) {
	c.certGetter.WithLogger(l)
}

// StartReloader starts the underlying [FileCertReloader] background ticker until ctx is canceled.
func (c *FileTLSConfigGetter) StartReloader(ctx context.Context) {
	c.certGetter.StartReload(ctx)
}
