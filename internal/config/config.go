package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"github.com/rs/zerolog/log"
)

// Config represents the main configuration structure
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
	Enabled     bool   `koanf:"enabled"`
	ExfilPath   string `koanf:"exfil_path"`   // e.g. "/api/v1/phish/exfil"
	TemplateDir string `koanf:"template_dir"` // embedded fallback
}

type TLSConfig struct {
	Enabled  bool   `koanf:"enabled"`
	Domain   string `koanf:"domain"`
	Email    string `koanf:"email"`
	CertFile string `koanf:"cert_file"`
	KeyFile  string `koanf:"key_file"`
	AutoTLS  bool   `koanf:"auto_tls"`
}

type LogConfig struct {
	Level  string `koanf:"level" validate:"oneof=debug info warn error"`
	Format string `koanf:"format" validate:"oneof=json console"`
}

// LoadConfig loads configuration from YAML file and environment variables.
// Secrets are loaded from an encrypted .age file if present.
func LoadConfig(configPath string) (*Config, error) {
	k := koanf.New(".")

	// Load from config file
	if err := k.Load(file.Provider(configPath), yaml.Parser()); err != nil {
		return nil, fmt.Errorf("load config file: %w", err)
	}

	// Load from environment variables (prefix: WUZEN_)
	if err := k.Load(env.Provider("WUZEN_", ".", func(s string) string {
		return strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(s, "WUZEN_")), "_", ".")
	}), nil); err != nil {
		return nil, fmt.Errorf("load env: %w", err)
	}

	// Load secrets if exists
	secretsPath := strings.Replace(configPath, "config.yaml", "secrets.yaml.age", 1)
	if _, err := os.Stat(secretsPath); err == nil {
		decrypted, err := DecryptSecrets(secretsPath)
		if err != nil {
			log.Warn().Err(err).Msg("failed to decrypt secrets, using config values")
		} else {
			// Load secrets directly into main koanf
			_ = k.Load(secretsToKoanf(decrypted), nil)
		}
	}

	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	// Set defaults
	setDefaults(&cfg)

	// Validate
	if err := validateConfig(&cfg); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

func setDefaults(cfg *Config) {
	if cfg.Server.ReadTimeout == 0 {
		cfg.Server.ReadTimeout = 30
	}
	if cfg.Server.WriteTimeout == 0 {
		cfg.Server.WriteTimeout = 15
	}
	if cfg.Server.IdleTimeout == 0 {
		cfg.Server.IdleTimeout = 60
	}
	if cfg.Database.Path == "" {
		cfg.Database.Path = "data/badger"
	}
	if cfg.Log.Level == "" {
		cfg.Log.Level = "info"
	}
	if cfg.Log.Format == "" {
		cfg.Log.Format = "json"
	}
}

func validateConfig(cfg *Config) error {
	if cfg.Server.Host == "" {
		return fmt.Errorf("server.host is required")
	}
	if cfg.Server.Port <= 0 || cfg.Server.Port > 65535 {
		return fmt.Errorf("server.port must be between 1 and 65535")
	}
	if cfg.Server.MetricsPort < 0 || cfg.Server.MetricsPort > 65535 {
		return fmt.Errorf("server.metrics_port must be between 0 and 65535")
	}
	if cfg.Telegram.MainToken == "" {
		return fmt.Errorf("telegram.main_token is required")
	}
	if cfg.Telegram.MainChatID == 0 {
		return fmt.Errorf("telegram.main_chat_id is required")
	}
	if cfg.Database.Path == "" {
		return fmt.Errorf("database.path is required")
	}
	if cfg.Log.Level != "" && cfg.Log.Level != "debug" && cfg.Log.Level != "info" && cfg.Log.Level != "warn" && cfg.Log.Level != "error" {
		return fmt.Errorf("log.level must be one of: debug, info, warn, error")
	}
	if cfg.Log.Format != "" && cfg.Log.Format != "json" && cfg.Log.Format != "console" {
		return fmt.Errorf("log.format must be one of: json, console")
	}
	return nil
}

// secretsToKoanf creates a koanf provider from Secrets for merging
func secretsToKoanf(s *Secrets) *KoanfProvider {
	return &KoanfProvider{
		data: map[string]any{
			"telegram": map[string]any{
				"main_token":   s.Telegram.MainToken,
				"notify_token": s.Telegram.NotifyToken,
				"keylog_token": s.Telegram.KeylogToken,
				"screen_token": s.Telegram.ScreenToken,
			},
		},
	}
}

// KoanfProvider implements koanf.Provider for a simple map
type KoanfProvider struct {
	data map[string]any
}

func (p *KoanfProvider) ReadBytes() ([]byte, error) {
	return nil, nil // Not used when Read() is implemented
}

func (p *KoanfProvider) Read() (map[string]any, error) {
	return p.data, nil
}

// GetServerReadTimeout returns read timeout as time.Duration
func (c *Config) GetServerReadTimeout() time.Duration {
	return time.Duration(c.Server.ReadTimeout) * time.Second
}

// GetServerWriteTimeout returns write timeout as time.Duration
func (c *Config) GetServerWriteTimeout() time.Duration {
	return time.Duration(c.Server.WriteTimeout) * time.Second
}

// GetServerIdleTimeout returns idle timeout as time.Duration
func (c *Config) GetServerIdleTimeout() time.Duration {
	return time.Duration(c.Server.IdleTimeout) * time.Second
}

// SecretsPath returns the expected path for the secrets file based on config path
func SecretsPath(configPath string) string {
	return strings.Replace(configPath, "config.yaml", "secrets.yaml.age", 1)
}

// ConfigDir returns the directory containing the config file
func ConfigDir(configPath string) string {
	return filepath.Dir(configPath)
}
