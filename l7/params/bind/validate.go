// Copyright 2026
// license that can be found in the LICENSE file.

package bind

import (
	"fmt"
	"net"
	"net/netip"
	"strconv"
)

// ValidateBindFullAddr validates addr as either a "unix:<path>" socket address
// or a valid "host:port" network endpoint.
func ValidateBindFullAddr(addr string) error {
	a := NewAddr(addr)

	if a.IsUnix() {
		_, err := a.ExtractUnixSocketPath()
		return checkErrValidate(fullAddrMsgSuf, err)
	}

	host, port, err := net.SplitHostPort(a.BindAddr)
	if err := checkErrValidate(fullAddrMsgSuf, err); err != nil {
		return err
	}

	if err := ValidateBindHost(host); err != nil {
		return checkErrValidate(fullAddrMsgSuf, err)
	}

	if err := ValidateBindPort(port); err != nil {
		return checkErrValidate(fullAddrMsgSuf, err)
	}

	return nil
}

// ValidateBindHost validates that bindHost is a syntactically valid IPv4 or IPv6 address.
func ValidateBindHost(bindHost string) error {
	_, err := netip.ParseAddr(bindHost)
	return checkErrValidate(hostMsgSuf, err)
}

// ValidateBindPort validates that bindPort is a base-10 integer in the range 1..65535.
func ValidateBindPort(bindPort string) error {
	portInt, err := strconv.ParseUint(bindPort, 10, 16)
	if err != nil {
		return checkErrValidate(portMsgSuf, fmt.Errorf("not number '%w'", err))
	}

	if portInt < 1 || portInt > 65535 {
		return checkErrValidate(portMsgSuf, fmt.Errorf("should > 0 and <= 65535"))
	}

	return nil
}

const maxUnixMode = 0o777

// ValidateUnixSocketMode validates that mode is an octal file permission string in the range 1..777.
func ValidateUnixSocketMode(mode string) error {
	_, err := validateUnixSocketMode(mode)
	return err
}

func validateUnixSocketMode(mode string) (int, error) {
	errVal := -1
	modeInt, err := strconv.ParseUint(mode, 8, 16)
	if err != nil {
		return errVal, checkErrValidate(unixSocketModeMsgSuf, fmt.Errorf("not number '%w'", err))
	}

	if modeInt < 1 || modeInt > maxUnixMode {
		return errVal, checkErrValidate(
			unixSocketModeMsgSuf,
			fmt.Errorf(
				"should > 0 and <= %d (%o in base 8)",
				maxUnixMode,
				maxUnixMode,
			),
		)
	}

	return int(modeInt), nil
}
