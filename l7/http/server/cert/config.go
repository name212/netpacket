// Copyright 2026
// license that can be found in the LICENSE file.

package cert

import (
	"context"
	"crypto/tls"
	"log/slog"
	"time"
)

type TLSConfigGetter interface {
	GetTLSConfig() *tls.Config
	WithLogger(*slog.Logger)
	StartReloader(ctx context.Context)
}

type DirectTLSConfigGetter struct {
	conf *tls.Config
}

func NewDirectTLSConfigGetter(c *tls.Config) *DirectTLSConfigGetter {
	if c != nil {
		c = c.Clone()
		FillTLSConfigDefaults(c)
	}

	return &DirectTLSConfigGetter{
		conf: c,
	}
}

func (c *DirectTLSConfigGetter) GetTLSConfig() *tls.Config {
	return c.conf
}

func (c *DirectTLSConfigGetter) WithLogger(*slog.Logger) {}

func (c *DirectTLSConfigGetter) StartReloader(ctx context.Context) {}

type FileTLSConfigGetter struct {
	conf       *tls.Config
	certGetter *FileCertReloader
}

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

func (c *FileTLSConfigGetter) GetTLSConfig() *tls.Config {
	return c.conf
}

func (c *FileTLSConfigGetter) WithLogger(l *slog.Logger) {
	c.certGetter.WithLogger(l)
}

func (c *FileTLSConfigGetter) StartReloader(ctx context.Context) {
	c.certGetter.StartReload(ctx)
}
