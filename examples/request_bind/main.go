// Copyright 2026
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/url"
	"time"

	"github.com/name212/netpacket/host"
	"github.com/name212/netpacket/l7/http/client"
)

var path = "/status"

func main() {
	urlPtr := flag.String("url", "", "request over url")
	socketPtr := flag.String("unix", "", "request over unix-socket")
	socketPathPtr := flag.String("unix-path", path, "request path over unix-socket")

	flag.Parse()

	socket := *socketPtr
	u := *urlPtr

	if socket != "" {
		path = *socketPathPtr
		doWithUnixSocket(socket)
		return
	}

	targetURL := "http://127.0.0.1:22280/"
	if u != "" {
		parsed, err := url.Parse(u)
		if err != nil {
			log.Fatal(err)
		}

		path = parsed.Path
		q := parsed.Query().Encode()
		if q != "" {
			path += "?" + q
		}

		targetURL = fmt.Sprintf("%s://%s", parsed.Scheme, parsed.Host)
	}

	doWithURL(targetURL)
}

func doWithURL(targetURL string) {
	addr, err := client.NewURLStrAddr(targetURL)
	if err != nil {
		log.Fatal(err)
	}

	runRequests(addr)

	doRequestExample("default")

	doRequestExample("over vboxnet iface", client.WithOverInterfaceName("vboxnet0"))
}

func doWithUnixSocket(socPath string) {
	addr := client.NewUnixPathAddr(socPath)
	runRequests(addr)
}

func runRequests(addr client.Addr) {
	defIface, err := host.DefaultNetInterface(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	overIPStrOpt, err := client.WithOverIPString("192.168.58.1")
	if err != nil {
		log.Fatal(err)
	}

	overIPDockerStrOpt, err := client.WithOverIPString("172.17.0.1")
	if err != nil {
		log.Fatal(err)
	}

	overIPOpt, err := client.WithOverIP(defIface.V4Addr.Addr())
	if err != nil {
		log.Fatal(err)
	}

	clientOverIPStrOpt, err := client.WithClientOverIPString("192.168.58.1")
	if err != nil {
		log.Fatal(err)
	}

	clientOverIPDockerStrOpt, err := client.WithClientOverIPString("172.17.0.1")
	if err != nil {
		log.Fatal(err)
	}

	clientOverIPOpt, err := client.WithClientOverIP(defIface.V4Addr.Addr())
	if err != nil {
		log.Fatal(err)
	}

	clD, err := client.NewClient(addr, client.WithClientTimeout(5*time.Second))
	if err != nil {
		log.Fatal(err)
	}

	doRequest("default client", clD, client.WithUserAgent("client/default"))

	doRequest("over ip str 192.168.56.1 no bind ip", clD, overIPStrOpt, client.WithUserAgent("client/192.168.56.1"))

	doRequest("over ip str docker 172.17.0.1", clD, overIPDockerStrOpt, client.WithUserAgent("client/docker/172.17.0.1"))

	doRequest("over ip struct default iface", clD, overIPOpt, client.WithUserAgent("client/default/iface/ip"))

	doRequest("over default iface", clD, client.WithOverInterface(defIface), client.WithUserAgent("client/default/iface"))

	doRequest("over vboxnet0 iface name", clD, client.WithOverInterfaceName("vboxnet0"), client.WithUserAgent("client/vboxnet0"))

	doRequest("over not found iface name", clD, client.WithOverInterfaceName("eth7"), client.WithUserAgent("client/eth7"))

	doRequest("over down enp0s31f6 iface", clD, client.WithOverInterfaceName("enp0s31f6"), client.WithUserAgent("client/enp0s31f6"))

	doRequestWithNewClient("default client", addr, client.WithClientUserAgent("new/client/default"))

	doRequestWithNewClient("over ip str 192.168.56.1 no bind ip", addr, clientOverIPStrOpt, client.WithClientUserAgent("new/client/192.168.56.1"))

	doRequestWithNewClient("over ip str docker 172.17.0.1", addr, clientOverIPDockerStrOpt, client.WithClientUserAgent("new/client/docker/172.17.0.1"))

	doRequestWithNewClient("over ip struct default iface", addr, clientOverIPOpt, client.WithClientUserAgent("new/client/default/iface/ip"))

	doRequestWithNewClient("over default iface", addr, client.WithClientOverInterface(defIface), client.WithClientUserAgent("new/client/default/iface"))

	doRequestWithNewClient("over vboxnet0 iface name", addr, client.WithClientOverInterfaceName("vboxnet0"), client.WithClientUserAgent("new/client/vboxnet0"))

	doRequestWithNewClient("over not found iface name", addr, client.WithClientOverInterfaceName("eth7"), client.WithClientUserAgent("new/client/eth7"))

	doRequestWithNewClient("over down enp0s31f6 iface", addr, client.WithClientOverInterfaceName("enp0s31f6"), client.WithClientUserAgent("new/client/enp0s31f6"))
}

func doRequestWithNewClient(msg string, addr client.Addr, opts ...client.ClientOpt) {
	opts = append(opts, client.WithClientTimeout(5*time.Second))
	cl, err := client.NewClient(addr, opts...)
	if err != nil {
		log.Fatal(err)
	}

	doRequest(fmt.Sprintf("Over new client: %s", msg), cl)
}

func doRequestExample(msg string, opts ...client.RequestOpt) {
	urlExample, err := url.Parse("https://example.com")
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("--- Request example %s ---", msg)
	defer log.Print("---")

	opts = append(
		opts,
		client.WithUserAgent("curl/7.54.1"),
		client.WithLogger(slog.Default()),
		client.WithLogResponseBodyWhenError(slog.LevelError, 512),
	)

	body, err := client.GetURL(context.Background(), urlExample, opts...)
	outBody(body, err)
}

func doRequest(msg string, cl *client.Client, opts ...client.RequestOpt) {
	log.Printf("--- %s ---", msg)
	defer log.Print("---")

	body, err := cl.Get(context.Background(), path, opts...)
	outBody(body, err)
}

func outBody(body *client.ResponseBody, err error) {
	if err != nil {
		log.Printf("Request FAILED: %v", err)
		log.Print("Body:")
		bStr, err := body.ReadString()
		if err != nil {
			log.Printf("Body read failed: %v", err)
			return
		}
		log.Printf("%s", bStr)
		return
	}

	log.Printf("Request success. Body:")
	bStr, err := body.ReadString()
	if err != nil {
		log.Printf("Body read failed: %v", err)
		return
	}

	log.Printf("%s", bStr)
}
