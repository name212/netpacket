// Copyright 2026
// license that can be found in the LICENSE file.

package log

// Structured log attribute keys shared between HTTP client and server loggers.
const (
	UserAttr        = "user"
	MethodAttr      = "method"
	PathAttr        = "path"
	UserAgentAttr   = "agent"
	RequestLenAttr  = "request_len"
	ResponseLenAttr = "response_len"
	StatusCodeAttr  = "status"
	LogTypeAttr     = "logt"
	ErrAttr         = "error"
)

// Standard log messages for completed HTTP requests.
const (
	OKRequestMsg   = "Request OK"
	FailRequestMsg = "Request error"
)
