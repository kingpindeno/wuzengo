# WUZENGO Architecture

## Overview

WUZENGO is a Go rewrite of the WUZEN C2 (Command & Control) server, designed as a single static binary with zero runtime dependencies. It provides a Telegram Bot-based C2 infrastructure with WebSocket and HTTP long-poll transports, an embedded phishing kit, and a web dashboard with VNC support.

## System Components

```
┌─────────────────────────────────────────────────────────────────────┐
│                        WUZENGO C2 Server                            │
├─────────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌───────────┐  │
│  │   HTTP      │  │  WebSocket  │  │  Telegram   │  │  Metrics  │  │
│  │   Server    │  │    Hub      │  │    Bot      │  │  (Prom)   │  │
│  │  (Gin)      │  │  (Gorilla)  │  │ (tgbotapi)  │  │           │  │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘  └─────┬─────┘  │
│         │                │                │               │        │
│         └────────────────┼────────────────┼───────────────┘        │
│                          ▼                ▼                        │
│                   ┌─────────────────────────────┐                  │
│                   │      BadgerDB Registry      │                  │
│                   │  (Devices, Commands, Queue) │                  │
│                   └─────────────────────────────┘                  │
└─────────────────────────────────────────────────────────────────────┘
                              │
          ┌───────────────────┼───────────────────┐
          ▼                   ▼                   ▼
┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐
│   Android       │ │  Web Dashboard  │ │  Phishing       │
│   Agents        │ │  (VNC Client)   │ │  Victims        │
└─────────────────┘ └─────────────────┘ └─────────────────┘
```

## Core Packages

### `internal/c2` — C2 Server Core

**Server** (`server.go`, `routes.go`, `handlers.go`)
- Gin-based HTTP server with separate metrics port
- WebSocket upgrade handling for agent commands and VNC
- Legacy endpoint compatibility (Node.js WUZEN)
- Request routing and middleware

**Registry** (`registry.go`)
- BadgerDB-backed persistent storage
- Device lifecycle (create, get, update, delete, list)
- Command queue with TTL-based expiration
- Forum topic indexing for Telegram integration
- Statistics aggregation

**Telegram Bot** (`telegram.go`)
- `go-telegram-bot-api` wrapper with polling
- Forum topic creation per device
- Custom reply keyboard for command dispatch
- Message routing to main group, notify, keylog, screen chats
- `BotInterface` for test mocking

**WebSocket Hub** (`ws.go`)
- Per-device connection management
- Read/Write pumps with heartbeat (30s ping)
- Command delivery via channel (backpressure handling)
- VNC frame broadcasting

### `internal/config` — Configuration Management

**Config Loading** (`config.go`)
- `koanf` for YAML + environment variable merging
- Environment prefix: `WUZEN_` (e.g., `WUZEN_SERVER_PORT=8080`)
- Default values and validation

**Secrets** (`secrets.go`)
- Age encryption (X25519) via `filippo.io/age`
- Encrypted file: `secrets.yaml.age`
- Private key from `AGE_SECRET_KEY` environment variable
- Key generation utility: `GenerateAgeKeyPair()`

### `internal/phishing` — Phishing Kit

**Templates** (`templates.go`)
- Embedded templates via `//go:embed`
- Template names: `binance`, `coinbase`, `metamask`, `trustwallet`, `exodus`
- `html/template` with auto-escaping

**Renderer** (`renderer.go`)
- `PhishData` struct: Target, BrandName, BrandLogo, ExfilEndpoint
- `RenderPhishPage()` and `RenderPhishPageMap()` for backwards compat

**Exfiltration** (`exfil.go`)
- HTTP handler for credential capture
- BadgerDB storage with key format: `phish:<timestamp>:<target>`
- Telegram forwarding of captured credentials

### `pkg/models` — Shared Data Models

| Model | Purpose |
|-------|---------|
| `Device` | Android device info + status + thread ID |
| `Command` | C2 command with type, payload, TTL, delivery status |
| `ExfilData` | Exfiltrated data with type-specific fields |
| `PhishExfil` | Phishing credentials + metadata (IP, UA) |
| `VNCFrame` | Screen capture frame (base64 PNG) + dimensions |

All models use `msgpack` tags for BadgerDB serialization and `json` tags for HTTP APIs.

### `pkg/telemetry` — Prometheus Metrics

- HTTP request duration, count, errors
- Active WebSocket connections
- Device count (online/offline)
- Command queue depth
- Phishing exfiltration count

## Data Flow

### Agent Registration
```
Agent → POST /api/v1/agent/register (Device JSON)
      → Registry.CreateDevice()
      → TelegramBot.CreateForumTopic()
      → Registry.UpdateDevice(threadID)
      → 200 OK {thread_id}
```

### Command Dispatch (Telegram → Agent)
```
Telegram User presses keyboard button
      → TelegramBot.handleMessage()
      → Registry.ListDevices() (online)
      → Registry.CreateCommand() per device
      → WSHub.SendCommand() if WS connected
      → Agent receives via WS or long-poll
```

### Exfiltration (Agent → Telegram)
```
Agent → POST /api/v1/agent/exfil (ExfilData)
      → Handler switches on ExfilType
      → Text: TelegramBot.SendToMainGroup()
      → Location: TelegramBot.SendLocation()
      → Camera: TelegramBot.SendPhoto()
```

### VNC Streaming
```
Agent → WS /api/v1/agent/vnc → WSHub.Register()
      → Agent sends binary frames via WS
      → WSHub.BroadcastVNC() (logs for now)
      → Dashboard WS /api/v1/agent/vnc → VNCClient renders canvas
```

### Phishing
```
Victim → GET /phish/<target> → RenderPhishPage()
       → Victim submits credentials → POST /api/v1/phish/exfil
       → StorePhishExfil() + TelegramBot.SendToMainGroup()
```

## Configuration Schema

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  metrics_port: 9090
  read_timeout: 30
  write_timeout: 15
  idle_timeout: 60

telegram:
  main_token: "123456:ABC..."
  main_chat_id: -1001234567890
  notify_token: ""
  notify_chat_id: 0
  keylog_token: ""
  keylog_chat_id: 0
  screen_token: ""
  screen_chat_id: 0
  use_webhook: false
  webhook_url: ""
  webhook_secret: ""

database:
  path: "data/badger"

phishing:
  enabled: true
  exfil_path: "/api/v1/phish/exfil"
  template_dir: ""

tls:
  enabled: false
  domain: ""
  email: ""
  cert_file: ""
  key_file: ""
  auto_tls: false

log:
  level: "info"
  format: "json"
```

Secrets (encrypted in `secrets.yaml.age`):
```yaml
telegram:
  main_token: "123456:ABC..."
  notify_token: "987654:DEF..."
  keylog_token: "111222:GHI..."
  screen_token: "333444:JKL..."
```

## Security Model

1. **Secrets Encryption**: Age (X25519) - private key never on disk
2. **Transport**: HTTPS/WSS recommended via TLS config or reverse proxy
3. **Authentication**: Telegram chat ID verification on all bot messages
4. **Input Validation**: Struct tags + manual validation in handlers
5. **Path Traversal**: Blocked in static asset handler
6. **Rate Limiting**: Not implemented (deploy behind reverse proxy)

## Deployment

### Single Binary
```bash
CGO_ENABLED=0 go build -ldflags="-s -w" -o wuzengo-c2server ./cmd/c2server
```

### With Config Wizard
```bash
./wuzengo-config-wizard -o /etc/wuzengo
export AGE_SECRET_KEY="AGE-SECRET-KEY-..."
./wuzengo-c2server -config /etc/wuzengo/config.yaml
```

### Systemd Service
```ini
[Unit]
Description=WUZENGO C2 Server
After=network.target

[Service]
Type=simple
ExecStart=/opt/wuzengo/wuzengo-c2server -config /etc/wuzengo/config.yaml
Environment=AGE_SECRET_KEY=AGE-SECRET-KEY-...
Restart=on-failure
User=wuzengo
Group=wuzengo

[Install]
WantedBy=multi-user.target
```

## Testing

```bash
# Unit tests
go test ./...

# Integration tests (requires build tag)
go test -tags=integration ./testutils/...

# Race detection
go test -race ./...
```

## Extending

### Adding New Command Types
1. Add to `pkg/models/command.go` constants
2. Add keyboard button in `internal/c2/telegram.go`
3. Add mapping in `mapButtonToCommandType()`
4. Handle in agent implementation

### Adding Phishing Templates
1. Add `.tmpl` file to `web/phishing/templates/`
2. Use `{{.ExfilEndpoint}}` in form action
3. Template auto-discovered via `TemplateNames()`

### Custom Metrics
Add to `pkg/telemetry/telemetry.go` using `prometheus.NewCounterVec()` etc.