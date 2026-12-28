// Copyright 2026
// license that can be found in the LICENSE file.

package health

import "log/slog"

// HealthRequestOpts holds configuration options for an outbound health or readiness probe.
type HealthRequestOpts struct {
	logger     []*slog.Logger
	userAgent  string
	https      bool
	pathPrefix string
}

// HealthRequestOpt configures [HealthRequestOpts] for a health check request.
type HealthRequestOpt func(o *HealthRequestOpts)

// WithLogger attaches a structured logger to the health check request.
func WithLogger(logger *slog.Logger) HealthRequestOpt {
	return func(o *HealthRequestOpts) {
		if logger != nil {
			o.logger = []*slog.Logger{logger}
		}
	}
}

// WithHTTPS enables HTTPS (with certificate verification skipped) for the health check probe.
func WithHTTPS() HealthRequestOpt {
	return func(o *HealthRequestOpts) {
		o.https = true
	}
}

// WithPathPrefix prepends prefix to the health or readiness probe URL path.
func WithPathPrefix(prefix string) HealthRequestOpt {
	return func(o *HealthRequestOpts) {
		if prefix != "" {
			o.pathPrefix = prefix
		}
	}
}

func withLoggers(logger []*slog.Logger) HealthRequestOpt {
	return func(o *HealthRequestOpts) {
		o.logger = logger
	}
}

// WithUserAgent overrides the User-Agent header sent by the health check probe.
func WithUserAgent(ua string) HealthRequestOpt {
	return func(o *HealthRequestOpts) {
		if ua != "" {
			o.userAgent = ua
		}
	}
}
