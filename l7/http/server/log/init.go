// Copyright 2026
// license that can be found in the LICENSE file.

package log

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"

	"github.com/name212/netpacket/utils/value"
)

var (
	loggersMu                    = &sync.RWMutex{}
	loggers   map[string]*Logger = make(map[string]*Logger)

	// DefaultDestination is the output writer used when constructing a default JSON [slog.Logger].
	DefaultDestination io.Writer = os.Stdout
	// DefaultLevel is the minimum log level used when constructing a default JSON [slog.Logger].
	DefaultLevel slog.Leveler = slog.LevelInfo
)

// InitParams configures initialization of a server [Logger] instance.
type InitParams struct {
	// BindAddr is the server bind address used as the logger registry key and log attribute.
	BindAddr string
	// RequestDataConsumer extracts request-scoped metadata (client IP, user ID, request ID) from an [*http.Request].
	RequestDataConsumer RequestDataConsumer
	// NoAccessLogs disables [Logger.RequestOKSent] and [Logger.RequestErrorSent] access log entries when true.
	NoAccessLogs bool
}

// NewInitParams constructs and validates [InitParams] for bindAddr and requestDataConsumer.
// It panics if bindAddr is empty or requestDataConsumer is nil.
func NewInitParams(bindAddr string, requestDataConsumer RequestDataConsumer) *InitParams {
	r := &InitParams{
		BindAddr:            bindAddr,
		RequestDataConsumer: requestDataConsumer,
		NoAccessLogs:        false,
	}

	r.validateOrPanic()

	return r
}

// InitLog creates, registers, and returns a [Logger] configured by p and optional parent [slog.Logger].
func InitLog(p *InitParams, parent ...*slog.Logger) *Logger {
	p.validateOrPanic()

	initDefaultIfNeed(p, parent)

	return setLogger(
		p.BindAddr,
		p,
		initLogger(p, parent),
	)
}

func initLogger(p *InitParams, parent []*slog.Logger) *slog.Logger {
	var res *slog.Logger

	if len(parent) > 0 && parent[0] != nil {
		h := parent[0].Handler()
		res = slog.New(h)
	} else {
		res = slog.New(slog.NewJSONHandler(DefaultDestination, &slog.HandlerOptions{
			Level: DefaultLevel,
		}))

		if slog.Default() == nil {
			slog.SetDefault(res)
		}
	}

	res = res.With(
		logtAttrForLog(),
		bindAddrAttrForLog(p.BindAddr),
	)

	return res
}

func getLogger(bindAddr string) *Logger {
	loggersMu.RLock()
	defer loggersMu.RUnlock()

	res, ok := loggers[bindAddr]
	if !ok {
		return nil
	}

	return res
}

func initDefaultIfNeed(p *InitParams, parent []*slog.Logger) {
	if def := getLogger(DefaultLoggerBind); def != nil {
		return
	}

	setLogger(DefaultLoggerBind, p, initLogger(p, parent))
}

func setLogger(bindAddr string, p *InitParams, logger *slog.Logger) *Logger {
	loggersMu.Lock()
	defer loggersMu.Unlock()

	res := &Logger{
		Logger:              logger,
		requestDataConsumer: p.RequestDataConsumer,
		noAccess:            p.NoAccessLogs,
	}

	loggers[bindAddr] = res

	return res
}

func (p *InitParams) validateOrPanic() {
	var msg []string

	if p != nil {
		if p.BindAddr == "" {
			msg = append(msg, "bind address empty")
		}

		if value.IsNil(p.RequestDataConsumer) {
			msg = append(msg, "; request data consumer is nil")
		}
	} else {
		msg = append(msg, "log init params is nil")
	}

	if len(msg) > 0 {
		panic(
			fmt.Sprintf("invalid init logger params: %s",
				strings.Join(msg, "; "),
			),
		)
	}
}

// WithNoAccessLogs disables HTTP access logging on p and returns p.
func (p *InitParams) WithNoAccessLogs() *InitParams {
	p.NoAccessLogs = true
	return p
}
