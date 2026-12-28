# netpacket

Zero-dependency Go library (`stdlib` only) providing low-level network packet parsing (L3/L4), IP range CIDR summarization, Linux network devices (interfaces) discovery, and a batteries-included Layer 7 HTTP server, client, and healthcheck toolkit.

## Features

- **Zero external runtime dependencies**: Built strictly on the Go standard library (Go 1.27+).
- **Zero-copy L3/L4 packet decoding**: Parses IPv4 headers, IPv4 options, and UDP datagrams using subslices over the input buffer without unnecessary allocations.
- **IPv4 / IPv6 CIDR range summarization**: Splits arbitrary inclusive IP address ranges into minimal CIDR prefixes via `iter.Seq[netip.Prefix]`.
- **Native network devices (interfaces) & route inspection**: Discovers system network interfaces, operational states, aliases, MTU, IPv4/IPv6 prefixes, and active default gateway interfaces directly via Linux `NETLINK_ROUTE` sockets without external binaries or elevated privileges.
- **Production-ready HTTP/HTTPS/HTTP2 server**: Supports TCP and UNIX domain sockets, hot-reloading TLS certificates, built-in `/_healthz` and `/_readyz` probes, panic recovery, structured `slog` request logging, and graceful multi-server orchestration.
- **Resilient HTTP client**: Pooled `http.Client` instances over TCP or UNIX sockets with configurable retries, status validation, bounded error body logging, and generic `ReadAs[T]` response decoding.
- **CLI & ENV configuration**: Declarative flag and environment variable binding with prefix support and `scratch`-friendly container healthcheck subcommands (`_health`, `_ready`).

## Installation

```bash
go get https://github.com
```

## Package Overview

| Package | Description |
| :--- | :--- |
| `https://github.com` | Core `Header`, `Packet`, `Kinder` interfaces, `Kind` identifiers, and sentinel error wrappers. |
| `host` | Discovers Linux network interfaces, states, aliases, IPv4/IPv6 prefixes, routing reachability, and active default gateways via `NETLINK_ROUTE` syscalls. |
| `net/ip` | Summarizes inclusive IPv4/IPv6 address ranges into minimal `netip.Prefix` CIDR blocks. |
| `net/ip/v4` | Decodes IPv4 headers, control flags, IP options, and extracts embedded TCP/UDP transport packets. |
| `transport/udp` | Decodes 8-byte UDP headers and datagram payloads. |
| `transport/tcp` | Placeholder types and interfaces for TCP packet parsing (WIP). |
| `l7/params/unix` | Detects and extracts filesystem paths from `unix:/path` bind strings. |
| `l7/params/bind` | Parses and validates `host:port` and `unix:/path` bind addresses (with octal socket permissions) from CLI flags and ENV. |
| `l7/http/content` | MIME media type constants and helpers for `Content-Type` and `Content-Length` headers. |
| `l7/http/log` | Shared structured logging attribute keys and standard request outcome messages. |
| `l7/http/health` | Client functions and CLI subcommand runners (`_health`, `_ready`) for liveness/readiness probes. |
| `l7/http/server` | Configurable HTTP/HTTPS/HTTP2 server with graceful shutdown, health endpoints, and multi-server runners. |
| `l7/http/server/cert` | TLS configuration defaults and background certificate hot-reloading (`FileCertReloader`). |
| `l7/http/server/log` | Request-enriched `slog.Logger` wrapper and per-bind-address logger registry. |
| `l7/http/server/middleware` | Request context propagation for client IP, user ID, correlation request ID, logger, and error writer. |
| `l7/http/server/mux` | `http.ServeMux` wrapper routing unmatched paths through the server's structured 404 handler. |
| `l7/http/server/response` | Structured HTTP response writers (`OK`, `Created`, `Redirect`, `Head`, `Error`, `NotFound`, `Panic`). |
| `l7/http/client` | Pooled HTTP/HTTPS client supporting TCP/UNIX sockets, retries, status checks, and `ReadAs[T]`. |
| `l7/http/client/pool` | Generic type-safe wrapper over `sync.Pool`. |
| `utils/params` | Declarative CLI flag (`flag.FlagSet`) and environment variable parameter resolver. |
| `utils/strings` | Tab indentation, formatted line helpers, hex byte dumping, and alphanumeric random strings. |
| `utils/value` | Reflection-based `IsNil` check handling typed nil pointers, interfaces, slices, maps, and funcs. |

## Usage Examples

### 1. Parsing IPv4 and UDP Packets

```go
package main

import (
	"fmt"
	"log"

	v4 "github.com/name212/netpacket/net/ip/v4"
	"github.com/name212/netpacket/transport/udp"
)

func main() {
	rawPacket := []byte{
		0x45, 0x00, 0x00, 0x38, 0x56, 0xaf, 0x40, 0x00, 0x40, 0x11, 0x25, 0xe0, 0xac, 0x11,
		0x00, 0x03, 0x09, 0x09, 0x09, 0x09, 0x99, 0x7a, 0x00, 0x35, 0x00, 0x24, 0xbe, 0x5b,
		0x42, 0x22, 0x01, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x06, 0x67,
		0x6f, 0x6f, 0x67, 0x6c, 0x65, 0x03, 0x63, 0x6f, 0x6d, 0x00, 0x00, 0x01, 0x00, 0x01,
	}

	pkt, err := v4.ParsePacket(rawPacket)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("IPv4 %s -> %s (TTL=%d)\n", pkt.GetSourceIPString(), pkt.GetDestinationIPString(), pkt.GetTTL())

	tr, err := pkt.TransportPacket()
	if err != nil {
		log.Fatal(err)
	}

	if tr.Kind() == udp.Kind {
		dgram := v4.ToUDP(tr)
		fmt.Printf("UDP %d -> %d, payload=%d bytes\n", dgram.GetSourcePort(), dgram.GetDestinationPort(), len(dgram.GetPayload()))
	}
}
```

### 2. Summarizing IP Ranges into CIDR Subnets

```go
package main

import (
	"fmt"
	"log"
	"net/netip"

	"github.com/name212/netpacket/net/ip"
)

func main() {
	start := netip.MustParseAddr("192.168.1.10")
	end := netip.MustParseAddr("192.168.1.23")

	subnets, err := ip.SplitRangeToSubnets(start, end)
	if err != nil {
		log.Fatal(err)
	}

	for prefix := range subnets {
		fmt.Println(prefix) // 192.168.1.10/31, 192.168.1.12/30, 192.168.1.16/29
	}
}
```

### 3. Running an HTTP Server with CLI/ENV Bind Flags & Healthchecks

```go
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
```

### 4. Making HTTP Requests with Retries and Typed Decoding

```go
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
```

### 5. Inspecting Network Interfaces and Default Routes

```go
package main

import (
	"context"
	"fmt"
	"log"
	"net/netip"

	"github.com/name212/netpacket/host"
)

func main() {
	ctx := context.Background()

	defIface, err := host.DefaultNetInterface(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Default interface: %s (up=%v, v4=%s, defaultV4=%v, defaultV6=%v)\n",
		defIface.Name, defIface.IsUp(), defIface.V4Addr, defIface.IsDefaultV4, defIface.IsDefaultV6)

	target := netip.MustParseAddr("8.8.8.8")
	fmt.Printf("Can route %s via %s: %v\n", target, defIface.Name, defIface.CanRouted(target))

	ifaces, err := host.NetInterfaces(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("List all:\n")

	for _, i := range ifaces {
		fmt.Printf("interface: %s (up=%v, v4=%s, v6=%s defaultV4=%v, defaultV6=%v, mtu=%d)\n",
			i.Name, i.IsUp(), i.V4Addr, i.V6Addr, i.IsDefaultV4, i.IsDefaultV6, i.MTU)
	}
}

```

### 6. Making HTTP Requests over interfaces

```go
package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/url"
	"time"

	"github.com/name212/netpacket/host"
	"github.com/name212/netpacket/l7/http/client"
)

const path = "/status"

func main() {
	doWithURL("http://127.0.0.1:8080/")

	// doWithUnixSocket("/tmp/test.sock")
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

	opts = append(opts, client.WithUserAgent("curl/7.54.1"), client.WithLogger(slog.Default()), client.WithLogResponseBodyWhenError(slog.LevelError, 512))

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

```

#### Permissions & Linux Capabilities (`host`)

- **No elevated privileges required**: Querying links (`RTM_GETLINK`), addresses (`RTM_GETADDR`), and routing tables (`RTM_GETROUTE`) over `AF_NETLINK` (`NETLINK_ROUTE`) is a read-only kernel operation allowed for unprivileged users.
- **Container compatibility**: Works out of the box under `cap_drop: ALL`, non-root users, and `read_only: true` root filesystems without `CAP_NET_ADMIN` or `CAP_NET_RAW` (provided the container seccomp profile permits `socket(AF_NETLINK, ...)`).
- **OS support**: Currently implemented for Linux (`GOOS=linux`); other operating systems return an error wrapping `host.ErrOSNotImplemented`.

## Development

```bash
make test     # Run unit tests
make lint     # Run golangci-lint
make license  # Verify license headers across source files
```

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) for details.
