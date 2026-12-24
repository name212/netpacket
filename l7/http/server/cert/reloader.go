// Copyright 2026
// license that can be found in the LICENSE file.

package cert

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"
)

const (
	LogFileCertReloader         = "cert_reloader"
	LogFileCertReloaderDuration = LogFileCertReloader + "_" + "duration"
	LogFileCertReloaderNextTime = LogFileCertReloader + "_" + "next_time"
)

type FileCertReloader struct {
	certFile string
	keyFile  string
	cert     atomic.Pointer[tls.Certificate]
	logger   *slog.Logger
	d        time.Duration
	dStr     string
}

func NewFileCertReloader(certFile, keyFile string, reloadTime time.Duration) (*FileCertReloader, error) {
	r := &FileCertReloader{
		certFile: certFile,
		keyFile:  keyFile,
		d:        reloadTime,
		dStr:     reloadTime.String(),
	}

	if err := r.Reload(); err != nil {
		return nil, err
	}

	return r, nil
}

func (r *FileCertReloader) WithLogger(l *slog.Logger) {
	var lr *slog.Logger

	if l != nil {
		lr = l.With(slog.Bool(LogFileCertReloader, true))
	}

	r.logger = lr
}

func (r *FileCertReloader) Reload() error {
	cert, err := tls.LoadX509KeyPair(r.certFile, r.keyFile)
	if err != nil {
		return fmt.Errorf(
			"cannot load server certificates from cert path '%s' and key path '%s': %w",
			r.certFile,
			r.keyFile,
			err,
		)
	}
	r.cert.Store(&cert)
	return nil
}

func (r *FileCertReloader) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return r.cert.Load(), nil
}

func (r *FileCertReloader) StartReload(ctx context.Context) {
	if r.d < 1 {
		if r.logger != nil {
			r.logger.Warn("reloader ticker not started because passed zero duration")
			return
		}
	}

	go func() {
		r.logReloadTick("certificates reloader ticker started")

		ticker := time.NewTicker(r.d)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				if r.logger != nil {
					r.logger.Info("certificates ticker stopped")
					return
				}
			case <-ticker.C:
				if r.logger != nil {
					r.logger.Info("start reload certificates")
				}
				msg := "reload certificates success"
				if err := r.Reload(); err != nil {
					msg = "cannot reload certificated"
					if r.logger != nil {
						r.logger.Error("cannot reload certificated", slog.String("error", err.Error()))
					}
					msg += ", but ticker continue"
				}

				r.logReloadTick(msg)
			}
		}
	}()
}

func (r *FileCertReloader) logReloadTick(msg string) {
	if r.logger == nil {
		return
	}

	nextTime := time.Now().Add(r.d).String()

	r.logger.Info(
		msg,
		slog.Bool(LogFileCertReloader, true),
		slog.String(LogFileCertReloaderDuration, r.dStr),
		slog.String(LogFileCertReloaderNextTime, nextTime),
	)
}
