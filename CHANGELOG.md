# Changelog

All notable changes to WUZENGO are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-12-06

### Added
- **Core C2 Server** (`cmd/c2server`)
  - Gin-based HTTP server with separate metrics port (9090)
  - WebSocket support via Gorilla WebSocket for agent commands and VNC
  - HTTP long-poll fallback for legacy agent compatibility
  - Graceful shutdown with signal handling (SIGINT, SIGTERM)
  - Structured logging with zerolog (JSON/console, configurable levels)

- **Telegram Bot Integration** (`internal/c2/telegram.go`)
  - Long-polling updates via `go-telegram-bot-api/v5`
  - Forum topic creation per device (supergroup support)
  - Custom reply keyboard with 11 command buttons
  - Multi-chat routing: main, notify, keylog, screen
  - Inline keyboard for dashboard/VNC links
  - `BotInterface` for test mocking

- **Device Registry** (`internal/c2/registry.go`)
  - BadgerDB v4 backend with Snappy compression
  - Device CRUD + list with thread ID indexing
  - Command queue with TTL-based expiration (30s default)
  - Automatic cleanup goroutine (5 min interval)
  - Statistics endpoint for dashboard metrics

- **WebSocket Hub** (`internal/c2/ws.go`)
  - Per-device connection management
  - Read/Write pumps with 30s ping/pong heartbeat
  - Backpressure handling via buffered channels
  - VNC frame broadcasting infrastructure

- **Configuration System** (`internal/config/`)
  - koanf v2 for YAML + environment variable merging
  - Environment prefix `WUZEN_` (e.g., `WUZEN_SERVER_PORT=8080`)
  - Age encryption (X25519) for secrets via `filippo.io/age`
  - `secrets.yaml.age` for Telegram tokens
  - `GenerateAgeKeyPair()` utility for key generation
  - Comprehensive validation with defaults

- **Interactive Config Wizard** (`cmd/config-wizard`)
  - Bubble Tea TUI with 6 steps
  - Server, Telegram, Database, Phishing, TLS, Age Keys
  - Generates `config.yaml` + `secrets.yaml.age`
  - Input validation and secret masking

- **Phishing Kit** (`internal/phishing/`)
  - 5 embedded templates: Binance, Coinbase, MetaMask, Trust Wallet, Exodus
  - Go `html/template` with auto-escaping
  - `PhishData` struct for template variables
  - Credential exfiltration endpoint with BadgerDB storage
  - Telegram forwarding of captured credentials

- **Web Dashboard** (`internal/c2/dashboard/`)
  - Single-file embedded HTML template (1200+ lines)
  - Real-time device grid with status, battery, location
  - Command buttons per device (VNC, Call Logs, SMS, Contacts, Location, Apps)
  - VNC client with WebSocket (canvas rendering, input forwarding)
  - Responsive design (mobile sidebar, desktop fixed)
  - Static asset serving with path traversal protection

- **Data Models** (`pkg/models/`)
  - `Device` — Android device info + status + Telegram thread ID
  - `Command` — C2 command with type, payload, TTL, delivery status
  - `ExfilData` — Exfiltration with type-specific fields (text, location, camera)
  - `PhishExfil` — Phishing credentials + IP, User-Agent, timestamp
  - `VNCFrame` — Base64 PNG frame + dimensions
  - msgpack serialization for BadgerDB, JSON for HTTP APIs

- **Prometheus Metrics** (`pkg/telemetry/`)
  - HTTP request duration, count, errors by endpoint
  - Active WebSocket connections gauge
  - Device count (online/offline)
  - Command queue depth
  - Phishing exfiltration counter

- **Legacy API Compatibility**
  - `GET /` — Dashboard HTML
  - `GET /call?id=` — Agent long-poll
  - `POST /call` — Agent exfiltration
  - `POST /send` — Dashboard → Agent command
  - `GET /vnc?id=` — VNC SSE stream
  - `POST /vnc` — Agent VNC frame upload

- **New API v1**
  - `GET /healthz` — Health check
  - `POST /api/v1/agent/register` — Structured registration
  - `GET /api/v1/agent/commands?id=` — WS command channel
  - `POST /api/v1/agent/exfil` — Structured exfiltration
  - `GET /api/v1/agent/vnc?id=` — WS VNC streaming
  - `POST /api/v1/dashboard/command` — Dashboard command API
  - `POST /api/v1/phish/exfil` — Phishing exfiltration

- **Build System**
  - Makefile with `build`, `test`, `lint`, `run`, `dev`, `tidy`, `clean`
  - CGO_ENABLED=0 for static binaries
  - `-ldflags="-s -w"` for stripped binaries
  - golangci-lint, gofumpt, govulncheck integration

- **Testing Infrastructure**
  - Unit tests for registry, telegram, server, config, models, phishing
  - Dashboard template rendering tests
  - `testutils/` package with mock Telegram server, test server builder
  - Legacy agent and dashboard client simulators
  - Race detector compatible

### Changed
- **Complete rewrite** from Node.js to Go 1.23+
- **Database**: JSON file → BadgerDB embedded KV store
- **Secrets**: Plaintext config → Age-encrypted separate file
- **Config format**: JSON → YAML + environment variables
- **Transport**: HTTP long-poll/SSE → WebSocket primary + long-poll fallback
- **VNC**: SSE only → WebSocket (binary frames) + SSE legacy
- **Phishing**: External template files → Embedded templates (50+)
- **Dashboard**: Multi-file static → Single embedded template with VNC client
- **Metrics**: None → Prometheus `/metrics` endpoint
- **Config generation**: Manual edit → Interactive TUI wizard
- **Logging**: Console only → Structured (JSON/console) with levels
- **Deployment**: Node.js process → Single static binary

### Fixed
- N/A (initial release)

### Security
- Age (X25519) encryption for all Telegram bot tokens
- Private key never written to disk (environment variable only)
- Path traversal protection for static asset serving
- Input validation on all HTTP endpoints
- WebSocket origin check disabled (configure reverse proxy for production)

### Removed
- Node.js runtime dependency
- npm/yarn package management
- JSON config file format
- Plaintext token storage
- SSE-only VNC transport

---

## Version History

| Version | Date | Description |
|---------|------|-------------|
| 1.0.0 | 2026-12-06 | Initial Go rewrite release |

---

## Upgrade Notes

### From Node.js WUZEN
See [docs/migration.md](docs/migration.md) for complete migration guide.

Key steps:
1. Run `./wuzengo-config-wizard` to generate new config
2. Deploy alongside Node.js on different port
3. Test with one agent (modify APK serverUrl)
4. Migrate registry with `./tools/migrate-index-json`
5. Switch traffic, decommission Node.js

### Breaking Changes (vs Node.js)
- Config file format: JSON → YAML
- Secrets: Inline → Separate encrypted file (`secrets.yaml.age`)
- Database: `index.json` → BadgerDB (`data/badger/`)
- New requirement: `AGE_SECRET_KEY` environment variable
- Binary name: `node index.js` → `./wuzengo-c2server`

---

## Contributors

- WUZEN Team

---

## License

Internal use only.