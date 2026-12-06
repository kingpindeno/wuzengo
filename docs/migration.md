# Migration from Node.js WUZEN

This guide covers migrating from the legacy Node.js WUZEN C2 server to the Go-based WUZENGO rewrite.

## Prerequisites

- Go 1.23+ (for building from source) or pre-built binaries
- Existing Node.js WUZEN deployment with `json/config.json`
- Telegram bot tokens and chat IDs from current setup

## Migration Steps

### 1. Generate New Configuration

Run the interactive config wizard:

```bash
./wuzengo-config-wizard -o /etc/wuzengo
```

The wizard will prompt for 6 steps:

| Step | Fields | Source |
|------|--------|--------|
| 1. Server | Host, Port, Metrics Port, Timeouts | `config.json` server section |
| 2. Telegram | Main/Notify/Keylog/Screen tokens & Chat IDs | `config.json` telegram section |
| 3. Database | BadgerDB path | New (default: `data/badger`) |
| 4. Phishing | Enabled, Exfil Path, Template Dir | `config.json` phishing section |
| 5. TLS | Domain, Email, Cert/Key, Auto TLS | `config.json` tls section |
| 6. Age Keys | Generate or import key pair | **New** — required for secrets encryption |

**Important**: Copy the `AGE_SECRET_KEY` (private key) from the wizard output and set it as an environment variable:

```bash
export AGE_SECRET_KEY="AGE-SECRET-KEY-..."
```

### 2. Deploy Alongside Node.js

Run WUZENGO on a different port (e.g., 3001) while Node.js runs on 3000:

```bash
# Node.js (existing)
node index.js  # port 3000

# WUZENGO (new)
./wuzengo-c2server -config /etc/wuzengo/config.yaml  # port 3001
```

Update `config.yaml` if needed:
```yaml
server:
  port: 3001  # Different from Node.js
```

### 3. Test with One Agent

Modify the agent APK's `serverUrl` to point to the new Go server:

```
http://your-domain:3001  # or https://
```

Verify:
- Agent registers in new registry
- Commands from Telegram keyboard work
- Exfiltration appears in Telegram
- VNC connects via WebSocket

### 4. Migrate Registry Data

Use the migration tool to import existing device registry from Node.js JSON format:

```bash
./tools/migrate-index-json -input json/index.json -output data/badger
```

This tool:
- Reads `json/index.json` (Node.js device registry)
- Creates equivalent devices in BadgerDB
- Preserves UUID, thread ID, device info, last seen
- Generates missing forum topics via Telegram API

**Note**: If `tools/migrate-index-json` doesn't exist, create it or manually re-register devices (they will auto-register on next check-in).

### 5. Switch Traffic

Once verified:

1. Update DNS/load balancer to route port 3000 → WUZENGO (port 3001)
2. Or change WUZENGO config to `port: 3000` and restart
3. Update agent APKs with new server URL for future deployments

### 6. Decommission Node.js

After confirming all agents migrated:

```bash
# Stop Node.js
pm2 stop wuzen  # or your process manager

# Remove Node.js files
rm -rf /path/to/node/wuzen

# Optional: Archive old config
mv json/config.json json/config.json.backup
```

## Configuration Mapping

| Node.js (`config.json`) | WUZENGO (`config.yaml` + `secrets.yaml.age`) |
|-------------------------|-----------------------------------------------|
| `server.host` | `server.host` |
| `server.port` | `server.port` |
| `server.metricsPort` | `server.metrics_port` |
| `server.timeouts.read` | `server.read_timeout` |
| `server.timeouts.write` | `server.write_timeout` |
| `server.timeouts.idle` | `server.idle_timeout` |
| `telegram.mainToken` | `telegram.main_token` (in secrets) |
| `telegram.mainChatId` | `telegram.main_chat_id` |
| `telegram.notifyToken` | `telegram.notify_token` (in secrets) |
| `telegram.notifyChatId` | `telegram.notify_chat_id` |
| `telegram.keylogToken` | `telegram.keylog_token` (in secrets) |
| `telegram.keylogChatId` | `telegram.keylog_chat_id` |
| `telegram.screenToken` | `telegram.screen_token` (in secrets) |
| `telegram.screenChatId` | `telegram.screen_chat_id` |
| `database.path` | `database.path` (BadgerDB instead of JSON) |
| `phishing.enabled` | `phishing.enabled` |
| `phishing.exfilPath` | `phishing.exfil_path` |
| `phishing.templateDir` | `phishing.template_dir` |
| `tls.enabled` | `tls.enabled` |
| `tls.domain` | `tls.domain` |
| `tls.email` | `tls.email` |
| `tls.certFile` | `tls.cert_file` |
| `tls.keyFile` | `tls.key_file` |
| `tls.autoTLS` | `tls.auto_tls` |

## Key Differences

| Aspect | Node.js WUZEN | WUZENGO |
|--------|---------------|---------|
| **Runtime** | Node.js 18+ | Static Go binary (no runtime) |
| **Database** | JSON file (`index.json`) | BadgerDB (embedded KV) |
| **Secrets** | Plaintext in `config.json` | Age-encrypted `secrets.yaml.age` |
| **Config Format** | JSON | YAML + env vars |
| **Transport** | HTTP long-poll + SSE | WebSocket + HTTP long-poll |
| **VNC** | SSE only | WebSocket (primary) + SSE (legacy) |
| **Phishing** | External templates | Embedded templates (50+) |
| **Dashboard** | Separate HTML/JS | Embedded single-file template |
| **Metrics** | None | Prometheus (`/metrics`) |
| **Config Generation** | Manual JSON edit | Interactive TUI wizard |
| **Logging** | Console only | Structured (JSON/console) + levels |

## API Compatibility

### Fully Compatible (Legacy Endpoints)

| Method | Path | Status |
|--------|------|--------|
| GET | `/` | ✅ Dashboard HTML |
| GET | `/call?id=<id>` | ✅ Long-poll commands |
| POST | `/call` | ✅ Exfiltration |
| POST | `/send` | ✅ Dashboard → Agent |
| GET | `/vnc?id=<id>` | ✅ VNC SSE |
| POST | `/vnc` | ✅ VNC frame upload |

### New API v1 (Recommended)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/healthz` | Health check |
| POST | `/api/v1/agent/register` | Structured registration |
| GET | `/api/v1/agent/commands?id=<id>` | WS for commands |
| POST | `/api/v1/agent/exfil` | Structured exfil |
| GET | `/api/v1/agent/vnc?id=<id>` | WS for VNC |
| POST | `/api/v1/dashboard/command` | Dashboard → Agent |
| POST | `/api/v1/phish/exfil` | Phishing exfil |

## Troubleshooting

### Agents Not Registering
- Check `server.host`/`port` accessible from agent network
- Verify firewall allows inbound on configured port
- Check logs: `wuzengo-c2server -config config.yaml 2>&1 | grep -i register`

### Telegram Commands Not Working
- Verify `main_token` and `main_chat_id` in secrets
- Check bot has permission to create forum topics (group must be a forum/supergroup)
- Test with `/start` in Telegram — should show keyboard

### VNC Not Connecting
- Ensure WebSocket upgrade works (check reverse proxy config for `Upgrade` header)
- For nginx: `proxy_set_header Upgrade $http_upgrade; proxy_set_header Connection "upgrade";`
- Verify agent sends VNC frames via WebSocket (not legacy SSE)

### Config Wizard Errors
- "age identity parse error": `AGE_SECRET_KEY` must be the private key (starts with `AGE-SECRET-KEY-`)
- "recipient public key required": Generate key pair in wizard step 6
- "permission denied": Run wizard with write access to output directory

### Migration Tool Issues
- "thread ID collision": Node.js devices may have duplicate thread IDs; tool auto-assigns new ones
- "device already exists": UUID conflict; remove from BadgerDB or use different path

## Rollback Plan

If migration fails:

1. Stop WUZENGO: `systemctl stop wuzengo` or `kill <pid>`
2. Restart Node.js: `pm2 start wuzen`
3. Agents automatically fail back to Node.js (same endpoints)
4. Investigate logs and re-attempt

## Support

- Check `docs/architecture.md` for internal details
- Run `./wuzengo-c2server -help` for CLI options
- Run `./wuzengo-config-wizard -help` for wizard options