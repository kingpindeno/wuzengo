package config

import (
	"os"
	"testing"

	"filippo.io/age"

	"github.com/stretchr/testify/require"
)

func TestLoadConfig_Success(t *testing.T) {
	// Generate a test age key pair
	identity, recipient, err := GenerateAgeKeyPair()
	require.NoError(t, err)

	// Create secrets and encrypt them
	secrets := &Secrets{
		Telegram: TelegramSecrets{
			MainToken:    "123456789:test_token",
			NotifyToken:  "987654321:test_token",
			KeylogToken:  "111222333:test_token",
			ScreenToken:  "444555666:test_token",
		},
	}

	tmpDir := t.TempDir()
	configPath := tmpDir + "/config.yaml"
	secretsPath := tmpDir + "/secrets.yaml.age"

	// Encrypt secrets
	require.NoError(t, EncryptSecrets(secrets, recipient, secretsPath))

	// Set the age identity for decryption
	os.Setenv("AGE_SECRET_KEY", identity)
	defer os.Unsetenv("AGE_SECRET_KEY")

	configYAML := `
server:
  host: "0.0.0.0"
  port: 3000
  metrics_port: 9090
  read_timeout: 30
  write_timeout: 15
  idle_timeout: 60
telegram:
  main_token: ""
  main_chat_id: 123456789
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
`

	require.NoError(t, os.WriteFile(configPath, []byte(configYAML), 0644))

	cfg, err := LoadConfig(configPath)
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Verify parsed values
	require.Equal(t, "0.0.0.0", cfg.Server.Host)
	require.Equal(t, 3000, cfg.Server.Port)
	require.Equal(t, 9090, cfg.Server.MetricsPort)
	require.Equal(t, 30, cfg.Server.ReadTimeout)
	require.Equal(t, 15, cfg.Server.WriteTimeout)
	require.Equal(t, 60, cfg.Server.IdleTimeout)
	require.Equal(t, "data/badger", cfg.Database.Path)
	require.Equal(t, true, cfg.Phishing.Enabled)
	require.Equal(t, "/api/v1/phish/exfil", cfg.Phishing.ExfilPath)
	require.Equal(t, false, cfg.TLS.Enabled)
	require.Equal(t, "info", cfg.Log.Level)
	require.Equal(t, "json", cfg.Log.Format)

	// Verify secrets were merged
	require.Equal(t, "123456789:test_token", cfg.Telegram.MainToken)
	require.Equal(t, int64(123456789), cfg.Telegram.MainChatID) // from config
}

func TestLoadConfig_Validation(t *testing.T) {
	// Generate a test age key pair for secrets
	identity, recipient, err := GenerateAgeKeyPair()
	require.NoError(t, err)

	secrets := &Secrets{
		Telegram: TelegramSecrets{
			MainToken:    "test",
			NotifyToken:  "test",
			KeylogToken:  "test",
			ScreenToken:  "test",
		},
	}

	tmpDir := t.TempDir()
	secretsPath := tmpDir + "/secrets.yaml.age"
	require.NoError(t, EncryptSecrets(secrets, recipient, secretsPath))
	os.Setenv("AGE_SECRET_KEY", identity)
	defer os.Unsetenv("AGE_SECRET_KEY")

	tests := []struct {
		name        string
		configYAML  string
		expectError bool
	}{
		{
			name: "missing server host",
			configYAML: `
server:
  host: ""
  port: 3000
telegram:
  main_token: "token"
  main_chat_id: 123
database:
  path: "data/badger"
phishing:
  enabled: true
tls:
  enabled: false
log:
  level: "info"
  format: "json"
`,
			expectError: true,
		},
		{
			name: "missing server port",
			configYAML: `
server:
  host: "0.0.0.0"
  port: 0
telegram:
  main_token: "token"
  main_chat_id: 123
database:
  path: "data/badger"
phishing:
  enabled: true
tls:
  enabled: false
log:
  level: "info"
  format: "json"
`,
			expectError: true,
		},
		{
			name: "missing telegram main_token",
			configYAML: `
server:
  host: "0.0.0.0"
  port: 3000
telegram:
  main_token: ""
  main_chat_id: 123
database:
  path: "data/badger"
phishing:
  enabled: true
tls:
  enabled: false
log:
  level: "info"
  format: "json"
`,
			expectError: true,
		},
		{
			name: "missing telegram main_chat_id",
			configYAML: `
server:
  host: "0.0.0.0"
  port: 3000
telegram:
  main_token: "token"
  main_chat_id: 0
database:
  path: "data/badger"
phishing:
  enabled: true
tls:
  enabled: false
log:
  level: "info"
  format: "json"
`,
			expectError: true,
		},
		{
			name: "missing database path",
			configYAML: `
server:
  host: "0.0.0.0"
  port: 3000
telegram:
  main_token: "token"
  main_chat_id: 123
database:
  path: ""
phishing:
  enabled: true
tls:
  enabled: false
log:
  level: "info"
  format: "json"
`,
			expectError: false, // database.path has a default value
		},
		{
			name: "invalid log level",
			configYAML: `
server:
  host: "0.0.0.0"
  port: 3000
telegram:
  main_token: "token"
  main_chat_id: 123
database:
  path: "data/badger"
phishing:
  enabled: true
tls:
  enabled: false
log:
  level: "invalid"
  format: "json"
`,
			expectError: true,
		},
		{
			name: "invalid log format",
			configYAML: `
server:
  host: "0.0.0.0"
  port: 3000
telegram:
  main_token: "token"
  main_chat_id: 123
database:
  path: "data/badger"
phishing:
  enabled: true
tls:
  enabled: false
log:
  level: "info"
  format: "invalid"
`,
			expectError: true,
		},
		{
			name: "valid config",
			configYAML: `
server:
  host: "0.0.0.0"
  port: 3000
  metrics_port: 9090
telegram:
  main_token: "token"
  main_chat_id: 123
database:
  path: "data/badger"
phishing:
  enabled: true
tls:
  enabled: false
log:
  level: "info"
  format: "json"
`,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			configPath := tmpDir + "/config.yaml"
			require.NoError(t, os.WriteFile(configPath, []byte(tt.configYAML), 0644))

			_, err := LoadConfig(configPath)
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDecryptSecrets(t *testing.T) {
	// Generate a test age key pair
	identity, recipient, err := GenerateAgeKeyPair()
	require.NoError(t, err)

	// Create secrets and encrypt them
	secrets := &Secrets{
		Telegram: TelegramSecrets{
			MainToken:    "123456789:test_token",
			NotifyToken:  "987654321:test_token",
			KeylogToken:  "111222333:test_token",
			ScreenToken:  "444555666:test_token",
		},
	}

	tmpDir := t.TempDir()
	secretsPath := tmpDir + "/secrets.yaml.age"

	// Encrypt secrets
	require.NoError(t, EncryptSecrets(secrets, recipient, secretsPath))

	// Test decryption with identity override
	decrypted, err := DecryptSecrets(secretsPath, identity)
	require.NoError(t, err)
	require.NotNil(t, decrypted)
	require.Equal(t, "123456789:test_token", decrypted.Telegram.MainToken)
	require.Equal(t, "987654321:test_token", decrypted.Telegram.NotifyToken)
	require.Equal(t, "111222333:test_token", decrypted.Telegram.KeylogToken)
	require.Equal(t, "444555666:test_token", decrypted.Telegram.ScreenToken)

	// Test decryption with env var
	os.Setenv("AGE_SECRET_KEY", identity)
	defer os.Unsetenv("AGE_SECRET_KEY")

	decrypted2, err := DecryptSecrets(secretsPath)
	require.NoError(t, err)
	require.Equal(t, decrypted.Telegram.MainToken, decrypted2.Telegram.MainToken)
}

func TestGenerateAgeKeyPair(t *testing.T) {
	identity, recipient, err := GenerateAgeKeyPair()
	require.NoError(t, err)
	require.NotEmpty(t, identity)
	require.NotEmpty(t, recipient)

	// Verify they can be parsed back
	_, err = age.ParseX25519Identity(identity)
	require.NoError(t, err)

	_, err = age.ParseX25519Recipient(recipient)
	require.NoError(t, err)
}

func TestEncryptSecrets(t *testing.T) {
	identity, recipient, err := GenerateAgeKeyPair()
	require.NoError(t, err)

	secrets := &Secrets{
		Telegram: TelegramSecrets{
			MainToken:    "test_token",
			NotifyToken:  "test_token",
			KeylogToken:  "test_token",
			ScreenToken:  "test_token",
		},
	}

	tmpDir := t.TempDir()
	outputPath := tmpDir + "/secrets.yaml.age"

	require.NoError(t, EncryptSecrets(secrets, recipient, outputPath))

	// Verify file exists and can be decrypted
	os.Setenv("AGE_SECRET_KEY", identity)
	defer os.Unsetenv("AGE_SECRET_KEY")

	decrypted, err := DecryptSecrets(outputPath)
	require.NoError(t, err)
	require.Equal(t, secrets.Telegram.MainToken, decrypted.Telegram.MainToken)
}