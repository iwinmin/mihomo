# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build Commands

```shell
go build                        # Basic build
go build -tags with_gvisor     # Build with gvisor tun stack (default)
make linux-amd64-v3            # Cross-compile via Makefile
make releases                  # Build all platform releases
make vet                       # Run tests
make lint                      # Run golangci-lint
```

Single test:
```shell
go test ./path/to/package -v -run TestName
```

## Project Overview

Mihomo is a rule-based proxy kernel (Clash fork) supporting VMess, VLESS, Shadowsocks, Trojan, Snell, TUIC, Hysteria protocols. It includes a built-in DNS server, netfilter/TPROXY support, and RESTful API controller.

Entry point: `main.go`

## Architecture

```
main.go → hub.Parse() → hub/executor + hub/route
                      ↓
              config.Parse() → tunnel + listener + dns + rules
```

**Key packages:**

- `hub/` - Coordination: hub.go (Parse, ApplyConfig), executor (config execution), route (REST API)
- `tunnel/` - Traffic routing: tunnel.go, mode.go, connection.go handles packet flow through the proxy
- `adapter/` - Protocol implementations: `inbound/` handlers, `outbound/` proxies, `outboundgroup/` (URL_test, fallback, etc)
- `listener/` - Network listeners: HTTP, SOCKS, Mixed, TUIC, redirect, TPROXY, etc
- `dns/` - DNS server with DoH/DoT upstream, fake IP support
- `rules/` - Rule engine: domain, GEOIP, IPCIDR, process-based routing
- `config/` - Configuration parsing and initialization
- `constant/` - Constants, metadata, feature flags

**CLI commands:**
- `mihomo convert-ruleset <args>` - Convert ruleset format (in `rules/provider/`)
- `mihomo generate <args>` - Generate something (in `component/generator/`)

## Configuration

- Config path: `~/.config/mihomo/config.yaml` (or via `-f` flag)
- External controller: `-ext-ctl` (REST API), `-ext-ctl-unix` (unix socket), `-ext-ctl-pipe` (named pipe)
- Test config: `mihomo -t -f <path>`

## Dependencies

All dependencies vendored under `github.com/metacubex/*` (custom forks of clash upstream).