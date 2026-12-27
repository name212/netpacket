// Copyright 2026
// license that can be found in the LICENSE file.

package log

import "fmt"

// GetLogger returns the registered [Logger] for bindAddr or panics if none is found.
func GetLogger(bindAddr string) *Logger {
	res := getLogger(bindAddr)
	if res == nil {
		panic(fmt.Sprintf("logger for bind addr '%s' not found", bindAddr))
	}

	return res
}

// GetLoggerOrNil returns the registered [Logger] for bindAddr, or nil if not registered.
func GetLoggerOrNil(bindAddr string) *Logger {
	return getLogger(bindAddr)
}
