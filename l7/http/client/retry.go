// Copyright 2026
// license that can be found in the LICENSE file.

package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// RetryDefaultSleep is the default backoff interval between retry attempts (5s).
const (
	RetryDefaultSleep = 5 * time.Second
)

// Sentinel errors and standard retryable HTTP status code sets.
var (
	// ErrRetryStop signals [Retrier] to stop retrying immediately.
	ErrRetryStop = fmt.Errorf("stop retry")
	// ErrRetryAttemptsExceeded indicates that all configured retry attempts have been exhausted.
	ErrRetryAttemptsExceeded = fmt.Errorf("all attempts exceeded")

	// RetryInternalErrorCodes lists 5xx server error status codes suitable for automatic retries.
	RetryInternalErrorCodes = []int{
		http.StatusInternalServerError,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout,
	}
	// RetryBadRequestCodes lists retryable 4xx status codes (such as 408 Request Timeout).
	RetryBadRequestCodes = []int{
		http.StatusRequestTimeout,
	}
)

// RetryFunc decides whether to retry after a failed attempt, returning the sleep duration or an error wrapping [ErrRetryStop].
type RetryFunc func(err error, attempt int, curSleep time.Duration, statusCode int, logger *slog.Logger) (time.Duration, error)

// Retrier executes retry backoff decisions across sequential HTTP request attempts.
// Retrier is stateful per request execution and is not safe for concurrent use across parallel requests.
type Retrier struct {
	f      RetryFunc
	logger *slog.Logger

	timer    *time.Timer
	curSleep time.Duration
	attempt  int
}

// NewRetrier creates a [Retrier] driven by decision callback f, or nil if f is nil.
func NewRetrier(f RetryFunc) *Retrier {
	if f == nil {
		return nil
	}

	return &Retrier{
		f: f,
	}
}

func (r *Retrier) clone() *Retrier {
	if r == nil {
		return nil
	}

	return &Retrier{
		f:      r.f,
		logger: r.logger,
	}
}

// WithLogger attaches a structured logger to r and returns r.
func (r *Retrier) WithLogger(logger *slog.Logger) *Retrier {
	if r != nil && logger != nil {
		r.logger = logger
	}

	return r
}

func (r *Retrier) makeRetry(ctx context.Context, err error, statusCode int) error {
	if r == nil {
		return ErrRetryStop
	}

	if ctxErr := ctx.Err(); ctxErr != nil {
		r.stopTimer()
		return fmt.Errorf("%w: %w", ErrRetryStop, ctxErr)
	}

	r.attempt++

	var errR error

	r.curSleep, errR = r.f(err, r.attempt, r.curSleep, statusCode, r.logger)

	if errR != nil {
		resErr := errR
		if !errors.Is(errR, ErrRetryStop) {
			resErr = fmt.Errorf("%w: %w", ErrRetryStop, errR)
		}

		r.stopTimer()

		return resErr
	}

	if r.curSleep > 0 {
		select {
		case <-ctx.Done():
			r.stopTimer()
			return fmt.Errorf("%w: context canceled with '%w' when retry on %w", ErrRetryStop, ctx.Err(), err)
		case <-r.getTimer().C:
			return nil
		}
	}

	return nil
}

func (r *Retrier) getTimer() *time.Timer {
	if r.timer != nil {
		r.timer.Reset(r.curSleep)
		return r.timer
	}

	r.timer = time.NewTimer(r.curSleep)

	return r.timer
}

func (r *Retrier) stopTimer() {
	if r.timer != nil {
		r.timer.Stop()
		r.timer = nil
	}
}

// NewAttemptsRetries creates a [Retrier] that retries up to attempts times with fixed delay sleep on transport errors or matching retryStatusCodes.
func NewAttemptsRetries(attempts int, sleep time.Duration, logConsumer LogFuncConsumer, retryStatusCodes ...int) *Retrier {
	f := newAttemptsRetryFunc(attempts, sleep, logConsumer, retryStatusCodes...)
	return NewRetrier(f)
}

func newAttemptsRetryFunc(attempts int, sleep time.Duration, logConsumer LogFuncConsumer, retryStatusCodes ...int) RetryFunc {
	if attempts < 1 {
		return nil
	}

	if sleep <= 0 {
		sleep = DefaultTimeoutSeconds * time.Second
	}

	sleepStr := sleep.String()

	codes := make(map[int]struct{}, len(retryStatusCodes))
	for _, c := range retryStatusCodes {
		codes[c] = struct{}{}
	}

	return func(err error, attempt int, _ time.Duration, statusCode int, logger *slog.Logger) (time.Duration, error) {
		lastErr := err
		if lastErr == nil {
			lastErr = fmt.Errorf("%w: %d", ErrInvalidStatusCode, statusCode)
		}

		if attempt > attempts {
			return 0, fmt.Errorf("%w: %w %d last error %w", ErrRetryStop, ErrRetryAttemptsExceeded, attempts + 1, lastErr)
		}

		if err == nil && statusCode > 0 {
			if _, ok := codes[statusCode]; !ok {
				return 0, fmt.Errorf("%w: last error %w", ErrRetryStop, lastErr)
			}
		}

		if logger != nil && logConsumer != nil {
			lf := logConsumer(logger)
			lastErrString := lastErr.Error()
			lf(
				"request failed do retry with sleep",
				slog.Int(LogRetryAttemptAttr, attempt),
				slog.String(LogRetrySleepAttr, sleepStr),
				slog.String(LogRetryErrAttr, lastErrString),
				slog.String(LogErrAttr, lastErrString),
				slog.Int(LogStatusCodeAttr, statusCode),
			)
		}

		return sleep, nil
	}
}
