// Copyright 2026
// license that can be found in the LICENSE file.

package path_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/name212/netpacket/l7/http/client"
	"github.com/name212/netpacket/l7/params/bind"
	"github.com/name212/netpacket/l7/params/unix"
	l7url "github.com/name212/netpacket/l7/url"
)

func TestUnixPrefixAndLegacyCompatibility(t *testing.T) {
	require.True(t, unix.IsUnix("unix:///var/run/app.sock"))
	require.True(t, unix.IsUnix("unix://./app.sock"))
	require.True(t, unix.IsUnix("unix:/var/run/app.sock"))
	require.False(t, unix.IsUnix("127.0.0.1:8080"))

	p, err := unix.ExtractUnixSocketPath("unix:///var/run/app.sock")
	require.NoError(t, err)
	require.Equal(t, "/var/run/app.sock", p)

	p, err = unix.ExtractUnixSocketPath("unix://./app.sock")
	require.NoError(t, err)
	require.Equal(t, "./app.sock", p)

	p, err = unix.ExtractUnixSocketPath("unix:/var/run/app.sock")
	require.NoError(t, err)
	require.Equal(t, "/var/run/app.sock", p)

	_, err = unix.ExtractUnixSocketPath("unix://")
	require.Error(t, err)

	_, err = unix.ExtractUnixSocketPath("unix:")
	require.Error(t, err)

	require.NoError(t, bind.ValidateBindFullAddr("unix:///tmp/test.sock"))
	require.NoError(t, bind.ValidateBindFullAddr("unix:/tmp/test.sock"))
}

func TestSplitUnixURL(t *testing.T) {
	cases := []struct {
		name     string
		raw      string
		wantSock string
		wantPath string
	}{
		{
			name:     "socket only",
			raw:      "unix:///var/run/socket.sock",
			wantSock: "/var/run/socket.sock",
			wantPath: "/",
		},
		{
			name:     "socket with api path",
			raw:      "unix:///var/run/socket.sock/api/v1/user",
			wantSock: "/var/run/socket.sock",
			wantPath: "/api/v1/user",
		},
		{
			name:     "socket with api path and query",
			raw:      "unix:///var/run/socket.sock/api/v1/user?id=42&active=true",
			wantSock: "/var/run/socket.sock",
			wantPath: "/api/v1/user?id=42&active=true",
		},
		{
			name:     "explicit colon delimiter without .sock suffix",
			raw:      "unix:///var/run/custom_ipc:/api/v1/user?id=7",
			wantSock: "/var/run/custom_ipc",
			wantPath: "/api/v1/user?id=7",
		},
		{
			name:     "relative socket with api path",
			raw:      "unix://./run/app.sock/health",
			wantSock: "./run/app.sock",
			wantPath: "/health",
		},
		{
			name:     "legacy single-colon prefix with api path",
			raw:      "unix:/var/run/socket.sock/api/v1/status",
			wantSock: "/var/run/socket.sock",
			wantPath: "/api/v1/status",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sock, httpPath, err := unix.SplitUnixURL(tc.raw)
			require.NoError(t, err)
			require.Equal(t, tc.wantSock, sock)
			require.Equal(t, tc.wantPath, httpPath)
		})
	}
}

func TestIsFullAndValidUnixScheme(t *testing.T) {
	uAbs, err := url.Parse("unix:///var/run/app.sock/api/v1/user")
	require.NoError(t, err)
	require.NoError(t, l7url.IsFullAndValid(uAbs))

	uRel, err := url.Parse("unix://./app.sock")
	require.NoError(t, err)
	require.NoError(t, l7url.IsFullAndValid(uRel))

	uLegacy, err := url.Parse("unix:/var/run/app.sock")
	require.NoError(t, err)
	require.NoError(t, l7url.IsFullAndValid(uLegacy))

	uEmpty, err := url.Parse("unix://")
	require.NoError(t, err)
	require.Error(t, l7url.IsFullAndValid(uEmpty))
}

func TestClientNewURLAddrUnixWithHTTPPath(t *testing.T) {
	u, err := url.Parse("unix:///var/run/socket.sock/api/v1/user?role=admin")
	require.NoError(t, err)

	addr, err := client.NewURLAddr(u)
	require.NoError(t, err)
	require.True(t, addr.IsUnix())
	require.Equal(t, "unix:///var/run/socket.sock", addr.Addr())
	require.Equal(t, "/api/v1/user", addr.URL().Path)
	require.Equal(t, "role=admin", addr.URL().RawQuery)

	sockPath, err := addr.ExtractUnixSocketPath()
	require.NoError(t, err)
	require.Equal(t, "/var/run/socket.sock", sockPath)

	strAddr, err := client.NewURLStrAddr("unix:///var/run/custom_sock:/v2/items")
	require.NoError(t, err)
	require.Equal(t, "unix:///var/run/custom_sock", strAddr.Addr())
	require.Equal(t, "/v2/items", strAddr.URL().Path)
}
