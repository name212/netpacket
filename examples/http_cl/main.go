// Copyright 2026
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/name212/netpacket/l7/http/client"
	"github.com/name212/netpacket/l7/params/bind"
)

type StatusResponse struct {
	Status string `json:"status"`
}

func main() {
	cli, err := client.NewClient(
		bind.NewAddr("127.0.0.1:8080"),
		client.WithClientTimeout(5*time.Second),
		client.WithClientRetryAttempts(3, time.Second, client.RetryInternalErrorCodes...),
	)
	if err != nil {
		log.Fatal(err)
	}

	body, err := cli.Get(context.Background(), "/status")
	if err != nil {
		log.Fatal(err)
	}

	res, err := body.ReadAs[StatusResponse]()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(res.Status)
}
