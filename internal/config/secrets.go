package config

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"filippo.io/age"
	"filippo.io/age/armor"
	"gopkg.in/yaml.v3"
)

// Secrets holds the decrypted secrets from the age-encrypted file
type Secrets struct {
	Telegram TelegramSecrets `yaml:"telegram"`
}

// TelegramSecrets holds Telegram bot tokens
type TelegramSecrets struct {
	MainToken    string `yaml:"main_token"`
	NotifyToken  string `yaml:"notify_token"`
	KeylogToken  string `yaml:"keylog_token"`
	ScreenToken  string `yaml:"screen_token"`
}

// DecryptSecrets decrypts an age-encrypted secrets file.
// The age identity (private key) is read from the AGE_SECRET_KEY environment variable.
// If identityOverride is provided (for testing), it will be used instead of the env var.
func DecryptSecrets(secretsPath string, identityOverride ...string) (*Secrets, error) {
	// Read identity from env (AGE_SECRET_KEY) or override
	identityStr := os.Getenv("AGE_SECRET_KEY")
	if len(identityOverride) > 0 && identityOverride[0] != "" {
		identityStr = identityOverride[0]
	}
	if identityStr == "" {
		return nil, fmt.Errorf("AGE_SECRET_KEY environment variable not set and no override provided")
	}

	identity, err := age.ParseX25519Identity(identityStr)
	if err != nil {
		return nil, fmt.Errorf("parse age identity: %w", err)
	}

	data, err := os.ReadFile(secretsPath)
	if err != nil {
		return nil, fmt.Errorf("read secrets file: %w", err)
	}

	// Decrypt armor using armor.NewReader
	armoredReader := armor.NewReader(bytes.NewReader(data))
	decryptedData, err := io.ReadAll(armoredReader)
	if err != nil {
		return nil, fmt.Errorf("decode armor: %w", err)
	}

	// Decrypt the age-encrypted data
	r, err := age.Decrypt(bytes.NewReader(decryptedData), identity)
	if err != nil {
		return nil, fmt.Errorf("decrypt secrets: %w", err)
	}

	plaintext, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read decrypted data: %w", err)
	}

	var secrets Secrets
	if err := yaml.Unmarshal(plaintext, &secrets); err != nil {
		return nil, fmt.Errorf("unmarshal secrets: %w", err)
	}

	return &secrets, nil
}

// EncryptSecrets encrypts secrets to an age-encrypted file.
// This is a helper function for generating the secrets.yaml.age file during setup.
// The recipient public key should be an X25519 public key in the format: age1...
func EncryptSecrets(secrets *Secrets, recipient string, outputPath string) error {
	recipientKey, err := age.ParseX25519Recipient(recipient)
	if err != nil {
		return fmt.Errorf("parse age recipient: %w", err)
	}

	// Marshal secrets to YAML
	data, err := yaml.Marshal(secrets)
	if err != nil {
		return fmt.Errorf("marshal secrets: %w", err)
	}

	// Encrypt with age
	var buf bytes.Buffer
	w, err := age.Encrypt(&buf, recipientKey)
	if err != nil {
		return fmt.Errorf("create encrypt writer: %w", err)
	}

	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("write encrypted data: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("close encrypt writer: %w", err)
	}

	// Write armor
	armorBuf := &bytes.Buffer{}
	armorWriter := armor.NewWriter(armorBuf)
	if _, err := armorWriter.Write(buf.Bytes()); err != nil {
		return fmt.Errorf("write armor data: %w", err)
	}

	if err := armorWriter.Close(); err != nil {
		return fmt.Errorf("close armor writer: %w", err)
	}

	// Write to file
	if err := os.WriteFile(outputPath, armorBuf.Bytes(), 0600); err != nil {
		return fmt.Errorf("write secrets file: %w", err)
	}

	return nil
}

// GenerateAgeKeyPair generates a new X25519 key pair for age encryption.
// Returns the identity (private key) and recipient (public key) as strings.
func GenerateAgeKeyPair() (identity, recipient string, err error) {
	id, err := age.GenerateX25519Identity()
	if err != nil {
		return "", "", fmt.Errorf("generate age identity: %w", err)
	}
	return id.String(), id.Recipient().String(), nil
}