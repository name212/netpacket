// Copyright 2026
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"log"
	"net/http"

	"github.com/name212/netpacket/l7/http/health"
	"github.com/name212/netpacket/l7/http/server"
	"github.com/name212/netpacket/l7/http/server/mux"
	"github.com/name212/netpacket/l7/http/server/response"
	"github.com/name212/netpacket/l7/params/bind"
)

func main() {
	bindParams := bind.DefaultBindAddrParams()
	bindParams.FullBindAddrDefault = "127.0.0.1:8080"

	// Exits with code 0/1 if invoked as `<binary> _health` or `<binary> _ready`
	health.DoHealthZCmd(bindParams)
	health.DoReadyZCmd(bindParams)

	router := mux.NewWithOwnNotFoundHandler()
	router.Mux().HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		response.OK(w, r, []byte("pong"))
	})

	err := server.StartTopLevelFromFlags(
		context.Background(),
		bindParams,
		server.WithHandler(router),
		server.WithPanicHandler(server.DummyPanicHandler),
	)
	if err != nil {
		log.Fatal(err)
	}
}
