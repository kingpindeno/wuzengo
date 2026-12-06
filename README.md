# WUZENGO

Go rewrite of WUZEN C2 server. Single binary, zero runtime deps.

## Quick Start

```bash
./wuzengo-config-wizard  # generates config.yaml + secrets.yaml.age
export AGE_SECRET_KEY="AGE-SECRET-KEY-..."  # from wizard output
./wuzengo-c2server -config config.yaml
```

## Features

- **Telegram Bot C2** with forum topics for device management
- **WebSocket + HTTP long-poll transport** for agent communication
- **Embedded phishing kit** (50+ templates for credential harvesting)
- **Web dashboard** with VNC support for remote screen viewing
- **BadgerDB persistence** for device registry and command queue
- **Age-encrypted secrets** for secure token storage
- **Interactive config wizard** (Bubble Tea TUI)
- **Prometheus metrics** endpoint
- **Backward compatible** with legacy Node.js WUZEN agents

## Architecture

```
┌─────────────┐     ┌──────────────────┐     ┌─────────────┐
│   Agent     │────▶│  C2 Server       │────▶│  Telegram   │
│  (Android)  │ WS  │  (Go, Gin, WS)   │ Bot │  Bot API    │
└─────────────┘     └──────────────────┘     └─────────────┘
                           │
                           ▼
                    ┌──────────────────┐
                    │  BadgerDB        │
                    │  (embedded KV)   │
                    └──────────────────┘
                           │
                           ▼
                    ┌──────────────────┐
                    │  Web Dashboard   │
                    │  (Gin + VNC)     │
                    └──────────────────┘
```

## Components

| Binary | Description |
|--------|-------------|
| `wuzengo-c2server` | Main C2 server (HTTP, WS, Telegram bot, metrics) |
| `wuzengo-config-wizard` | Interactive TUI configuration generator |

## Configuration

Configuration is split into two files:

- **config.yaml** — Non-sensitive settings (ports, paths, feature flags)
- **secrets.yaml.age** — Age-encrypted Telegram bot tokens

Run the config wizard to generate both:

```bash
./wuzengo-config-wizard -o /path/to/output
```

The wizard will prompt for:
1. Server (host, ports, timeouts)
2. Telegram (main/notify/keylog/screen bot tokens & chat IDs)
3. Database (BadgerDB path)
4. Phishing (enabled, exfil endpoint, template dir)
5. TLS (enabled, domain, Let's Encrypt, cert/key files)
6. Age encryption keys (generates identity/recipient pair)

**Important**: Set `AGE_SECRET_KEY` environment variable to the private key (identity) from the wizard output.

## Building

Requires Go 1.23+.

```bash
# Build all binaries
make build

# Or manually
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/c2server ./cmd/c2server
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/config-wizard ./cmd/config-wizard
```

## Running Tests

```bash
make test
# or
go test -v ./...
```

## Linting

```bash
make lint
# or
golangci-lint run ./...
gofumpt -l -e .
govulncheck ./...
```

## Directory Structure

```
.
├── cmd/
│   ├── c2server/        # Main server entry point
│   ├── config-wizard/   # Interactive config generator (Bubble Tea)
│   └── phishgen/        # Phishing template generator
├── internal/
│   ├── c2/              # Core C2 logic (server, registry, bot, WS)
│   ├── config/          # Configuration loading (koanf + age)
│   ├── phishing/        # Phishing kit (templates, rendering)
│   └── crypto/          # Crypto utilities
├── pkg/
│   ├── models/          # Shared data models (Device, Command, Exfil, etc.)
│   └── telemetry/       # Prometheus metrics
├── web/
│   ├── dashboard/       # Embedded web dashboard (HTML + VNC client)
│   └── phishing/        # Phishing templates (embedded)
├── configs/             # Example config files
└── testutils/           # Integration test utilities
```

## API Endpoints

### Legacy (Node.js compatible)
| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | Dashboard HTML |
| GET | `/call?id=<id>` | Agent long-poll for commands |
| POST | `/call` | Agent exfiltration |
| POST | `/send` | Dashboard command to agent |
| GET | `/vnc?id=<id>` | VNC SSE stream |
| POST | `/vnc` | Agent VNC frame upload |

### New API v1
| Method | Path | Description |
|--------|------|-------------|
| GET | `/healthz` | Health check |
| POST | `/api/v1/agent/register` | Agent registration |
| GET | `/api/v1/agent/commands?id=<id>` | Agent WebSocket for commands |
| POST | `/api/v1/agent/exfil` | Agent exfiltration |
| GET | `/api/v1/agent/vnc?id=<id>` | Agent VNC WebSocket |
| POST | `/api/v1/dashboard/command` | Dashboard command to agent |
| POST | `/api/v1/phish/exfil` | Phishing data exfiltration |
| GET | `/metrics` | Prometheus metrics (port 9090) |

## Command Types

| Type | Description |
|------|-------------|
| `📃 Get Call Logs` | Retrieve call history |
| `📩 Get All Messages` | Retrieve SMS messages |
| `👥 Get Contacts` | Retrieve contacts |
| `📱 Get All Apps` | Retrieve installed apps |
| `📍 Get Location` | Retrieve GPS location |
| `📶 Get SIM Info` | Retrieve SIM card info |
| `📸 Front Camera` | Capture front camera photo |
| `📸 Back Camera` | Capture back camera photo |
| `👤 Get Account List` | Retrieve accounts |
| `🖥️ Get System Info` | Retrieve device info |
| `vnc` | Initiate VNC session |

## Exfiltration Types

| Code | Type | Description |
|------|------|-------------|
| `t` | ExfilText | Text data (SMS, calls, contacts) |
| `l` | ExfilLocation | GPS coordinates |
| `c` | ExfilCamera | Camera capture (base64) |
| `a` | ExfilRegister | Device registration |
| `ac` | ExfilRegNew | New device registration |

## Security

- All Telegram bot tokens encrypted with **age** (X25519)
- Private key never written to disk (set via `AGE_SECRET_KEY` env var)
- BadgerDB with Snappy compression
- WebSocket connections with ping/pong heartbeat
- Path traversal protection for static assets
- Input validation on all endpoints

## License

Internal use only.