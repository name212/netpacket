# netpacket

Zero-dependency Go library (`stdlib` only) providing low-level network packet parsing (L3/L4), IP range CIDR summarization, Linux network device/route/TUN/firewall management, and a batteries-included Layer 7 HTTP server, client, and healthcheck toolkit.

## Features

- **Zero external runtime dependencies**: Built strictly on the Go standard library (Go 1.27+).
- **Zero-copy L3/L4 packet decoding**: Parses IPv4 headers, IPv4 options, and UDP datagrams using subslices over the input buffer without unnecessary allocations.
- **IPv4 / IPv6 CIDR range summarization**: Splits arbitrary inclusive IP address ranges into minimal CIDR prefixes via `iter.Seq[netip.Prefix]`.
- **Native network devices, routing & TUN/TAP lifecycle**: Discovers system network interfaces, manages IPv4/IPv6 routes (`RTM_NEWROUTE` / `RTM_DELROUTE`), and creates, updates, or destroys persistent Linux TUN/TAP devices (`TUNSETIFF` / `TUNSETPERSIST`) via native syscalls without external binaries.
- **Runtime & persistent Linux nftables firewall**: Atomically loads IPv4/IPv6 IP sets (`elements = { ... }`) and manages destination/source packet marking (for policy-based routing) and drop rules.
- **Production-ready HTTP/HTTPS/HTTP2 server**: Supports TCP and UNIX domain sockets, hot-reloading TLS certificates, built-in `/_healthz` and `/_readyz` probes (with optional path prefix), panic recovery, structured `slog` request logging, and graceful multi-server orchestration.
- **Resilient HTTP client**: Pooled `http.Client` instances over TCP or UNIX sockets with per-client or per-request source IP / network interface binding (`LocalAddr` and `SO_BINDTODEVICE`), configurable retries, status validation, bounded error body logging, and generic `ReadAs[T]` response decoding.
- **CLI & ENV configuration**: Declarative flag and environment variable binding with prefix support and `scratch`-friendly container healthcheck subcommands (`_health`, `_ready`).

## Installation

```bash
go get github.com/name212/netpacket
```

## Package Overview

| Package | Description |
| :--- | :--- |
| `net/packet` | Core `Header`, `Packet`, `Kinder` interfaces, `Kind` identifiers, and sentinel error wrappers. |
| `net/packet/ip` | Summarizes inclusive IPv4/IPv6 address ranges into minimal `netip.Prefix` CIDR blocks. |
| `net/packet/ip/v4` | Decodes IPv4 headers, control flags, IP options, and extracts embedded TCP/UDP transport packets. |
| `net/packet/transport/udp` | Decodes 8-byte UDP headers and datagram payloads. |
| `net/packet/transport/tcp` | Placeholder types and interfaces for TCP packet parsing (WIP). |
| `host` | Discovers Linux network interfaces, states, aliases, IPv4/IPv6 prefixes, and active default gateways via `NETLINK_ROUTE` syscalls. |
| `host/iface` | Defines `NetInterface` descriptors, `NetInterfaceState` enums, and address/routing reachability helpers. |
| `host/firewall` | Manages runtime and persistent Linux `nftables` IP sets (`elements = { ... }`) and destination/source mark or drop rules. |
| `host/route` | Inspects, adds, replaces, and deletes IPv4/IPv6 routing table entries via `NETLINK_ROUTE`. |
| `host/tun` | Creates, updates, inspects, and destroys persistent Linux TUN/TAP interfaces with upstream IP allocation and routing setup. |
| `l7/url` | URL validation, full path extraction, and idempotent path prefix/suffix manipulation helpers. |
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
| `l7/http/client` | Pooled HTTP/HTTPS client supporting TCP/UNIX sockets, source IP/interface binding, retries, status checks, and `ReadAs[T]`. |
| `l7/http/client/pool` | Generic type-safe wrapper over `sync.Pool`. |
| `utils/params` | Declarative CLI flag (`flag.FlagSet`) and environment variable parameter resolver. |
| `utils/strings` | Tab indentation, formatted line helpers, hex byte dumping, and alphanumeric random strings. |
| `utils/value` | Reflection-based `IsNil` check handling typed nil pointers, interfaces, slices, maps, and funcs. |

## Usage Examples

### 1. Parsing IPv4 and UDP Packets

See [./examples/net_pkg](./examples/net_pkg/main.go) example.

### 2. Summarizing IP Ranges into CIDR Subnets

See [./examples/ranges](./examples/ranges/main.go) example.

### 3. Running an HTTP Server with CLI/ENV Bind Flags & Healthchecks

See [./examples/server](./examples/server/main.go) example.

### 4. Making HTTP Requests with Retries and Typed Decoding

See [./examples/http_cl](./examples/http_cl/main.go) example.

### 5. Inspecting Network Interfaces and Default Routes

See [./examples/ifaces](./examples/ifaces/main.go) example.

### 6. Making HTTP Requests over Specific Interfaces or Source IPs

See [./examples/request_bind](./examples/request_bind/main.go) example.

### 7. Creating, Inspecting, and Destroying a Linux TUN Interface

See [./examples/tun](./examples/tun/main.go) example.

### 8. Split-Tunneling with Linux TUN, Routes, and nftables Firewall

See [./examples/firewall_tun](./examples/firewall_tun/main.go) example.

## Permissions & Linux Capabilities

- **`host` (read-only interface & route inspection)**:
  - **No elevated privileges required**: Querying links (`RTM_GETLINK`), addresses (`RTM_GETADDR`), and routing tables (`RTM_GETROUTE`) over `AF_NETLINK` (`NETLINK_ROUTE`) is a read-only kernel operation allowed for unprivileged users.
  - **Container compatibility**: Works out of the box under `cap_drop: ALL`, non-root users, and `read_only: true` root filesystems without `CAP_NET_ADMIN` or `CAP_NET_RAW` (provided the container seccomp profile permits `socket(AF_NETLINK, ...)`).
- **`host/route` (routing table mutations)**:
  - Requires **`CAP_NET_ADMIN`** (or `root`) to add, replace, or delete kernel routes (`RTM_NEWROUTE` / `RTM_DELROUTE`).
- **`host/firewall` (nftables IP sets & rules)**:
  - Requires **`CAP_NET_ADMIN`** (or `root`) to apply rulesets via `nft`.
  - When using `NewPersistentFirewall`, the process also needs write access to the configured `persistDir` (and to the main config file only if `WithAutoIncludeInConf` is explicitly enabled).
- **`host/tun` (TUN/TAP device lifecycle)**:
  - Requires **`CAP_NET_ADMIN`** (or `root`) and read/write access to `/dev/net/tun`.
  - In containers without pre-mounted `/dev/net/tun`, enabling `tun.WithCreateDevNode(true)` additionally requires **`CAP_MKNOD`** and device cgroup permission `c 10:200 rwm`; enabling `tun.WithChownDevNode(true)` with `WithOwnerUID` / `WithGroupGID` requires **`CAP_CHOWN`**.
- **`l7/http/client` (`bindHard` / `SO_BINDTODEVICE`)**:
  - Soft source IP binding (`LocalAddr`) requires no special privileges.
  - Hard device binding (`bindHard = true` in `WithClientOverInterfaceName` / `WithOverInterfaceName`) uses `SO_BINDTODEVICE` and requires **`CAP_NET_RAW`** (or `root`, or `CAP_NET_BIND_SERVICE` within the same network namespace on Linux 5.7+).
- **OS support**: `host`, `host/route`, `host/tun`, `host/firewall`, and `SO_BINDTODEVICE` are implemented for Linux (`GOOS=linux`); unsupported operating systems return an error wrapping the respective package's `ErrOSNotImplemented` sentinel error.

## Development

```bash
make test     # Run unit tests
make lint     # Run golangci-lint
make license  # Verify license headers across source files
```

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) for details.
