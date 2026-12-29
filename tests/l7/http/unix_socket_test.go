// Copyright 2026
// license that can be found in the LICENSE file.

package http_test

import (
	"context"
	"net/http"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/name212/netpacket/l7/http/client"
	"github.com/name212/netpacket/l7/http/server"
	"github.com/name212/netpacket/l7/http/server/mux"
	"github.com/name212/netpacket/l7/http/server/response"
	"github.com/name212/netpacket/l7/params/bind"
)

func TestServerAndClientOverUnixURL(t *testing.T) {
	// Intentionally omit ".sock" extension to exercise os.ModeSocket filesystem detection in SplitUnixURL.
	sockPath := filepath.Join(t.TempDir(), "unix.sock")
	bindAddr := bind.NewAddr("unix://" + sockPath)
	bindAddr.UnixSocketModeStr = "600"

	m := mux.NewWithOwnNotFoundHandler()
	m.Mux().HandleFunc("/api/v1/user", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		response.OK(w, r, []byte("user:"+id))
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Start(ctx, bindAddr,
			server.WithHandler(m),
			server.WithNoAccessLogs(),
		)
	}()

	rawURL := "unix://" + sockPath + "/api/v1/user?id=42"
	u, err := url.Parse(rawURL)
	require.NoError(t, err)

	var bodyStr string
	require.Eventually(t, func() bool {
		resp, reqErr := client.GetURL(ctx, u, client.WithTimeout(500*time.Millisecond))
		if reqErr != nil {
			return false
		}
		s, readErr := resp.ReadString()
		if readErr != nil {
			return false
		}
		bodyStr = s
		return true
	}, 3*time.Second, 25*time.Millisecond)

	require.Equal(t, "user:42", bodyStr)

	cancel()
	require.NoError(t, <-errCh)
}
