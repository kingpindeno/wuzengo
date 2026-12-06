# Task 1 Brief: Configuration System (`internal/config/`)

**Plan:** docs/superpowers/plans/2026-12-05-wuzengo-c2server-rewrite.md
**Task:** 1 of 12
**Project:** WUZENGO C2 Server Rewrite
**Working Tree:** /home/kingpin/Documents/WUZEN0/WUZEN

---

## Requirements (verbatim from plan)

### Files to Create
- `internal/config/config.go`
- `internal/config/secrets.go`
- `internal/config/config_test.go`

### Interfaces
- Consumes: `configs/config.yaml`, `configs/secrets.yaml.age`
- Produces: `Config` struct with typed fields; `LoadConfig(path string) (*Config, error)`

### Config Struct (exact from plan)

```go
type Config struct {
	Server   ServerConfig   `koanf:"server"`
	Telegram TelegramConfig `koanf:"telegram"`
	Database DatabaseConfig `koanf:"database"`
	Phishing PhishingConfig `koanf:"phishing"`
	TLS      TLSConfig      `koanf:"tls"`
	Log      LogConfig      `koanf:"log"`
}

type ServerConfig struct {
	Host         string `koanf:"host" validate:"required,hostname|ip"`
	Port         int    `koanf:"port" validate:"required,min=1,max=65535"`
	MetricsPort  int    `koanf:"metrics_port" validate:"min=1,max=65535"`
	ReadTimeout  int    `koanf:"read_timeout"`  // seconds
	WriteTimeout int    `koanf:"write_timeout"` // seconds
	IdleTimeout  int    `koanf:"idle_timeout"`  // seconds
}

type TelegramConfig struct {
	MainToken     string `koanf:"main_token" validate:"required"`
	MainChatID    int64  `koanf:"main_chat_id" validate:"required"`
	NotifyToken   string `koanf:"notify_token"`
	NotifyChatID  int64  `koanf:"notify_chat_id"`
	KeylogToken   string `koanf:"keylog_token"`
	KeylogChatID  int64  `koanf:"keylog_chat_id"`
	ScreenToken   string `koanf:"screen_token"`
	ScreenChatID  int64  `koanf:"screen_chat_id"`
	UseWebhook    bool   `koanf:"use_webhook"`
	WebhookURL    string `koanf:"webhook_url"`
	WebhookSecret string `koanf:"webhook_secret"`
}

type DatabaseConfig struct {
	Path string `koanf:"path" validate:"required"`
}

type PhishingConfig struct {
	Enabled    bool   `koanf:"enabled"`
	ExfilPath  string `koanf:"exfil_path"`   // e.g. "/api/v1/phish/exfil"
	TemplateDir string `koanf:"template_dir"` // embedded fallback
}

type TLSConfig struct {
	Enabled     bool   `koanf:"enabled"`
	Domain      string `koanf:"domain"`
	Email       string `koanf:"email"`
	CertFile    string `koanf:"cert_file"`
	KeyFile     string `koanf:"key_file"`
	AutoTLS     bool   `koanf:"auto_tls"`
}

type LogConfig struct {
	Level  string `koanf:"level" validate:"oneof=debug info warn error"`
	Format string `koanf:"format" validate:"oneof=json console"`
}
```

### Secrets Struct (decrypted from `secrets.yaml.age`)

```go
type Secrets struct {
	Telegram TelegramSecrets `yaml:"telegram"`
}

type TelegramSecrets struct {
	MainToken    string `yaml:"main_token"`
	NotifyToken  string `yaml:"notify_token"`
	KeylogToken  string `yaml:"keylog_token"`
	ScreenToken  string `yaml:"screen_token"`
}
```

### Global Constraints (from plan)
- Go version: 1.23+
- Single binary output: `CGO_ENABLED=0` for static Linux binary
- Configuration: YAML via Koanf; secrets encrypted with Age (`age-encryption/age`)
- Logging: Zerolog JSON output; `level` configurable (debug/info/warn/error)
- All comments and code in English only

---

## Test Requirements (exact from plan)

### Test 1: `TestLoadConfig_Success`
- Create temp config.yaml with valid values
- Mock Age decryption (or use test identity)
- Verify LoadConfig returns parsed Config with correct values
- Expected: PASS after implementation

### Test 2: `TestLoadConfig_Validation`
- Test missing required fields fail validation
- Use go-playground/validator or manual checks

---

## Implementation Steps (from plan)

1. **Step 1:** Write failing test for config loading (`internal/config/config_test.go`)
2. **Step 2:** Run test to verify it fails
3. **Step 3:** Implement `LoadConfig` in `internal/config/config.go`
4. **Step 4:** Implement `DecryptSecrets` in `internal/config/secrets.go`
5. **Step 5:** Run test to verify it passes
6. **Step 6:** Add validation test
7. **Step 7:** Commit

---

## Report Contract

Write full report to: `.superpowers/sdd/wuzengo-c2server/task-1-report.md`

Report must include:
- Status: DONE / DONE_WITH_CONCERNS / NEEDS_CONTEXT / BLOCKED
- Commits made (with SHAs)
- Test summary (which tests pass/fail)
- Any concerns or deviations from spec
- Files created/modified

Return only status, commits, one-line test summary, and concerns in your response.