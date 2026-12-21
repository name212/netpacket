// Copyright 2026
// license that can be found in the LICENSE file.

package health

import "log/slog"

type HealthRequestOpts struct {
	logger    []*slog.Logger
	userAgent string
	https     bool
}

type HealthRequestOpt func(o *HealthRequestOpts)

func WithLogger(logger *slog.Logger) HealthRequestOpt {
	return func(o *HealthRequestOpts) {
		if logger != nil {
			o.logger = []*slog.Logger{logger}
		}
	}
}

func WithHTTPS() HealthRequestOpt {
	return func(o *HealthRequestOpts) {
		o.https = true
	}
}

func withLoggers(logger []*slog.Logger) HealthRequestOpt {
	return func(o *HealthRequestOpts) {
		o.logger = logger
	}
}

func WithUserAgent(ua string) HealthRequestOpt {
	return func(o *HealthRequestOpts) {
		if ua != "" {
			o.userAgent = ua
		}
	}
}
