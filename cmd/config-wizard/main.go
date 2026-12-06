package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"wuzengo/internal/config"

	"github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var (
	outputDir string
)

var rootCmd = &cobra.Command{
	Use:   "config-wizard",
	Short: "Interactive WUZENGO configuration generator",
	Run: func(cmd *cobra.Command, args []string) {
		p := tea.NewProgram(initialModel())
		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.Flags().StringVarP(&outputDir, "output", "o", ".", "Output directory for config files")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// Step represents a wizard step
type Step int

const (
	StepServer Step = iota
	StepTelegram
	StepDatabase
	StepPhishing
	StepTLS
	StepAgeKey
	StepComplete
)

// Model is the Bubble Tea model for the config wizard
type Model struct {
	step        Step
	server      ServerModel
	telegram    TelegramModel
	database    DatabaseModel
	phishing    PhishingModel
	tls         TLSModel
	ageKey      AgeKeyModel
	err         error
	quitting    bool
	configPath  string
	secretsPath string
}

// ServerModel holds server configuration
type ServerModel struct {
	host         string
	port         string
	metricsPort  string
	readTimeout  string
	writeTimeout string
	idleTimeout  string
	focusIndex   int
	inputs       []*InputField
}

// TelegramModel holds Telegram configuration
type TelegramModel struct {
	mainToken     string
	mainChatID    string
	notifyToken   string
	notifyChatID  string
	keylogToken   string
	keylogChatID  string
	screenToken   string
	screenChatID  string
	useWebhook    bool
	webhookURL    string
	webhookSecret string
	focusIndex    int
	inputs        []*InputField
}

// DatabaseModel holds database configuration
type DatabaseModel struct {
	path       string
	focusIndex int
	inputs     []*InputField
}

// PhishingModel holds phishing configuration
type PhishingModel struct {
	enabled     bool
	exfilPath   string
	templateDir string
	focusIndex  int
	inputs      []*InputField
}

// TLSModel holds TLS configuration
type TLSModel struct {
	enabled   bool
	domain    string
	email     string
	certFile  string
	keyFile   string
	autoTLS   bool
	focusIndex int
	inputs    []*InputField
}

// AgeKeyModel holds age key generation state
type AgeKeyModel struct {
	identity     string
	recipient    string
	generated    bool
	focusIndex   int
	inputs       []*InputField
}

// InputField represents a single input field
type InputField struct {
	label       string
	value       *string
	placeholder string
	isSecret    bool
	required    bool
}

// initialModel returns the initial wizard model
func initialModel() Model {
	m := Model{
		step: StepServer,
	}
	m.server.init()
	m.telegram.init()
	m.database.init()
	m.phishing.init()
	m.tls.init()
	m.ageKey.init()
	return m
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}
	}

	switch m.step {
	case StepServer:
		return m.updateServer(msg)
	case StepTelegram:
		return m.updateTelegram(msg)
	case StepDatabase:
		return m.updateDatabase(msg)
	case StepPhishing:
		return m.updatePhishing(msg)
	case StepTLS:
		return m.updateTLS(msg)
	case StepAgeKey:
		return m.updateAgeKey(msg)
	case StepComplete:
		return m.updateComplete(msg)
	}
	return m, nil
}

// View renders the UI
func (m Model) View() string {
	if m.quitting {
		return "Wizard cancelled.\n"
	}

	if m.err != nil {
		return fmt.Sprintf("Error: %v\n", m.err)
	}

	switch m.step {
	case StepServer:
		return m.viewServer()
	case StepTelegram:
		return m.viewTelegram()
	case StepDatabase:
		return m.viewDatabase()
	case StepPhishing:
		return m.viewPhishing()
	case StepTLS:
		return m.viewTLS()
	case StepAgeKey:
		return m.viewAgeKey()
	case StepComplete:
		return m.viewComplete()
	}
	return ""
}

// ========== Server Step ==========

func (s *ServerModel) init() {
	s.host = "0.0.0.0"
	s.port = "8080"
	s.metricsPort = "9090"
	s.readTimeout = "30"
	s.writeTimeout = "15"
	s.idleTimeout = "60"
	s.inputs = []*InputField{
		{label: "Server Host", value: &s.host, placeholder: "0.0.0.0", required: true},
		{label: "Server Port", value: &s.port, placeholder: "8080", required: true},
		{label: "Metrics Port", value: &s.metricsPort, placeholder: "9090", required: false},
		{label: "Read Timeout (seconds)", value: &s.readTimeout, placeholder: "30", required: false},
		{label: "Write Timeout (seconds)", value: &s.writeTimeout, placeholder: "15", required: false},
		{label: "Idle Timeout (seconds)", value: &s.idleTimeout, placeholder: "60", required: false},
	}
	s.focusIndex = 0
}

func (m Model) updateServer(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			m.server.focusIndex = (m.server.focusIndex + 1) % len(m.server.inputs)
		case "shift+tab", "up":
			m.server.focusIndex = (m.server.focusIndex - 1 + len(m.server.inputs)) % len(m.server.inputs)
		case "enter":
			if m.server.validate() {
				m.step = StepTelegram
			} else {
				m.err = fmt.Errorf("server host and port are required")
			}
		case "backspace":
			field := m.server.inputs[m.server.focusIndex]
			if len(*field.value) > 0 {
				*field.value = (*field.value)[:len(*field.value)-1]
			}
		default:
			if len(msg.String()) == 1 {
				field := m.server.inputs[m.server.focusIndex]
				*field.value += msg.String()
			}
		}
	}
	return m, nil
}

func (s *ServerModel) validate() bool {
	return s.host != "" && s.port != ""
}

func (m Model) viewServer() string {
	var b strings.Builder
	b.WriteString("\n  ┌─ WUZENGO Config Wizard ─ Step 1/6: Server Configuration ─┐\n\n")
	for i, field := range m.server.inputs {
		cursor := " "
		if i == m.server.focusIndex {
			cursor = "►"
		}
		val := *field.value
		if val == "" {
			val = fmt.Sprintf("(%s)", field.placeholder)
		}
		required := ""
		if field.required {
			required = " *"
		}
		b.WriteString(fmt.Sprintf("  %s %s:%s %s\n", cursor, field.label, required, val))
	}
	b.WriteString("\n  [Tab/Shift+Tab] Navigate  [Enter] Next  [Esc] Quit\n")
	return b.String()
}

// ========== Telegram Step ==========

func (t *TelegramModel) init() {
	t.mainToken = ""
	t.mainChatID = ""
	t.notifyToken = ""
	t.notifyChatID = ""
	t.keylogToken = ""
	t.keylogChatID = ""
	t.screenToken = ""
	t.screenChatID = ""
	t.useWebhook = false
	t.webhookURL = ""
	t.webhookSecret = ""
	t.inputs = []*InputField{
		{label: "Main Bot Token", value: &t.mainToken, placeholder: "123456:ABC-DEF...", isSecret: true, required: true},
		{label: "Main Chat ID", value: &t.mainChatID, placeholder: "-1001234567890", required: true},
		{label: "Notify Bot Token", value: &t.notifyToken, placeholder: "optional", isSecret: true, required: false},
		{label: "Notify Chat ID", value: &t.notifyChatID, placeholder: "optional", required: false},
		{label: "Keylog Bot Token", value: &t.keylogToken, placeholder: "optional", isSecret: true, required: false},
		{label: "Keylog Chat ID", value: &t.keylogChatID, placeholder: "optional", required: false},
		{label: "Screen Bot Token", value: &t.screenToken, placeholder: "optional", isSecret: true, required: false},
		{label: "Screen Chat ID", value: &t.screenChatID, placeholder: "optional", required: false},
	}
	t.focusIndex = 0
}

func (m Model) updateTelegram(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			m.telegram.focusIndex = (m.telegram.focusIndex + 1) % len(m.telegram.inputs)
		case "shift+tab", "up":
			m.telegram.focusIndex = (m.telegram.focusIndex - 1 + len(m.telegram.inputs)) % len(m.telegram.inputs)
		case "enter":
			if m.telegram.validate() {
				m.step = StepDatabase
			} else {
				m.err = fmt.Errorf("main bot token and chat ID are required")
			}
		case "backspace":
			field := m.telegram.inputs[m.telegram.focusIndex]
			if len(*field.value) > 0 {
				*field.value = (*field.value)[:len(*field.value)-1]
			}
		default:
			if len(msg.String()) == 1 {
				field := m.telegram.inputs[m.telegram.focusIndex]
				*field.value += msg.String()
			}
		}
	}
	return m, nil
}

func (t *TelegramModel) validate() bool {
	return t.mainToken != "" && t.mainChatID != ""
}

func (m Model) viewTelegram() string {
	var b strings.Builder
	b.WriteString("\n  ┌─ WUZENGO Config Wizard ─ Step 2/6: Telegram Configuration ─┐\n\n")
	b.WriteString("  Required: Main Bot Token and Main Chat ID\n  Optional: Notify, Keylog, Screen bots\n\n")
	for i, field := range m.telegram.inputs {
		cursor := " "
		if i == m.telegram.focusIndex {
			cursor = "►"
		}
		val := *field.value
		if val == "" {
			val = fmt.Sprintf("(%s)", field.placeholder)
		} else if field.isSecret {
			val = strings.Repeat("*", len(val))
		}
		required := ""
		if field.required {
			required = " *"
		}
		b.WriteString(fmt.Sprintf("  %s %s:%s %s\n", cursor, field.label, required, val))
	}
	b.WriteString("\n  [Tab/Shift+Tab] Navigate  [Enter] Next  [Esc] Quit\n")
	return b.String()
}

// ========== Database Step ==========

func (d *DatabaseModel) init() {
	d.path = "data/badger"
	d.inputs = []*InputField{
		{label: "Database Path", value: &d.path, placeholder: "data/badger", required: true},
	}
	d.focusIndex = 0
}

func (m Model) updateDatabase(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if m.database.validate() {
				m.step = StepPhishing
			} else {
				m.err = fmt.Errorf("database path is required")
			}
		case "backspace":
			field := m.database.inputs[m.database.focusIndex]
			if len(*field.value) > 0 {
				*field.value = (*field.value)[:len(*field.value)-1]
			}
		default:
			if len(msg.String()) == 1 {
				field := m.database.inputs[m.database.focusIndex]
				*field.value += msg.String()
			}
		}
	}
	return m, nil
}

func (d *DatabaseModel) validate() bool {
	return d.path != ""
}

func (m Model) viewDatabase() string {
	var b strings.Builder
	b.WriteString("\n  ┌─ WUZENGO Config Wizard ─ Step 3/6: Database Configuration ─┐\n\n")
	for i, field := range m.database.inputs {
		cursor := " "
		if i == m.database.focusIndex {
			cursor = "►"
		}
		val := *field.value
		if val == "" {
			val = fmt.Sprintf("(%s)", field.placeholder)
		}
		required := ""
		if field.required {
			required = " *"
		}
		b.WriteString(fmt.Sprintf("  %s %s:%s %s\n", cursor, field.label, required, val))
	}
	b.WriteString("\n  [Enter] Next  [Esc] Quit\n")
	return b.String()
}

// ========== Phishing Step ==========

func (p *PhishingModel) init() {
	p.enabled = false
	p.exfilPath = "/api/v1/phish/exfil"
	p.templateDir = ""
	p.inputs = []*InputField{
		{label: "Exfil Path", value: &p.exfilPath, placeholder: "/api/v1/phish/exfil", required: false},
		{label: "Template Directory", value: &p.templateDir, placeholder: "optional (uses embedded)", required: false},
	}
	p.focusIndex = 0
}

func (m Model) updatePhishing(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			m.phishing.focusIndex = (m.phishing.focusIndex + 1) % (len(m.phishing.inputs) + 1) // +1 for enabled toggle
		case "shift+tab", "up":
			m.phishing.focusIndex = (m.phishing.focusIndex - 1 + len(m.phishing.inputs) + 1) % (len(m.phishing.inputs) + 1)
		case "enter":
			if m.phishing.focusIndex == 0 {
				m.phishing.enabled = !m.phishing.enabled
			} else {
				m.step = StepTLS
			}
		case "backspace":
			if m.phishing.focusIndex > 0 {
				field := m.phishing.inputs[m.phishing.focusIndex-1]
				if len(*field.value) > 0 {
					*field.value = (*field.value)[:len(*field.value)-1]
				}
			}
		case " ":
			if m.phishing.focusIndex == 0 {
				m.phishing.enabled = !m.phishing.enabled
			}
		default:
			if len(msg.String()) == 1 && m.phishing.focusIndex > 0 {
				field := m.phishing.inputs[m.phishing.focusIndex-1]
				*field.value += msg.String()
			}
		}
	}
	return m, nil

}

func (m Model) viewPhishing() string {
	var b strings.Builder
	b.WriteString("\n  ┌─ WUZENGO Config Wizard ─ Step 4/6: Phishing Configuration ─┐\n\n")
	// Enabled toggle
	cursor := " "
	if m.phishing.focusIndex == 0 {
		cursor = "►"
	}
	enabledStr := "disabled"
	if m.phishing.enabled {
		enabledStr = "enabled"
	}
	b.WriteString(fmt.Sprintf("  %s Phishing: [%s]\n\n", cursor, enabledStr))
	for i, field := range m.phishing.inputs {
		cursor = " "
		if m.phishing.focusIndex == i+1 {
			cursor = "►"
		}
		val := *field.value
		if val == "" {
			val = fmt.Sprintf("(%s)", field.placeholder)
		}
		b.WriteString(fmt.Sprintf("  %s %s: %s\n", cursor, field.label, val))
	}
	b.WriteString("\n  [Tab/Shift+Tab] Navigate  [Space/Enter] Toggle  [Enter] Next  [Esc] Quit\n")
	return b.String()
}

// ========== TLS Step ==========

func (t *TLSModel) init() {
	t.enabled = false
	t.domain = ""
	t.email = ""
	t.certFile = ""
	t.keyFile = ""
	t.autoTLS = false
	t.inputs = []*InputField{
		{label: "Domain", value: &t.domain, placeholder: "example.com", required: false},
		{label: "Email (for Let's Encrypt)", value: &t.email, placeholder: "admin@example.com", required: false},
		{label: "Cert File Path", value: &t.certFile, placeholder: "optional", required: false},
		{label: "Key File Path", value: &t.keyFile, placeholder: "optional", required: false},
	}
	t.focusIndex = 0
}

func (m Model) updateTLS(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			m.tls.focusIndex = (m.tls.focusIndex + 1) % (len(m.tls.inputs) + 2) // +2 for enabled and autoTLS toggles
		case "shift+tab", "up":
			m.tls.focusIndex = (m.tls.focusIndex - 1 + len(m.tls.inputs) + 2) % (len(m.tls.inputs) + 2)
		case "enter":
			if m.tls.focusIndex == 0 {
				m.tls.enabled = !m.tls.enabled
			} else if m.tls.focusIndex == 1 {
				m.tls.autoTLS = !m.tls.autoTLS
			} else {
				m.step = StepAgeKey
			}
		case " ":
			if m.tls.focusIndex == 0 {
				m.tls.enabled = !m.tls.enabled
			} else if m.tls.focusIndex == 1 {
				m.tls.autoTLS = !m.tls.autoTLS
			}
		case "backspace":
			if m.tls.focusIndex >= 2 {
				field := m.tls.inputs[m.tls.focusIndex-2]
				if len(*field.value) > 0 {
					*field.value = (*field.value)[:len(*field.value)-1]
				}
			}
		default:
			if len(msg.String()) == 1 && m.tls.focusIndex >= 2 {
				field := m.tls.inputs[m.tls.focusIndex-2]
				*field.value += msg.String()
			}
		}
	}
	return m, nil
}

func (m Model) viewTLS() string {
	var b strings.Builder
	b.WriteString("\n  ┌─ WUZENGO Config Wizard ─ Step 5/6: TLS Configuration ─┐\n\n")
	// Enabled toggle
	cursor := " "
	if m.tls.focusIndex == 0 {
		cursor = "►"
	}
	enabledStr := "disabled"
	if m.tls.enabled {
		enabledStr = "enabled"
	}
	b.WriteString(fmt.Sprintf("  %s TLS: [%s]\n", cursor, enabledStr))
	// AutoTLS toggle
	cursor = " "
	if m.tls.focusIndex == 1 {
		cursor = "►"
	}
	autoTLSStr := "disabled"
	if m.tls.autoTLS {
		autoTLSStr = "enabled (Let's Encrypt)"
	}
	b.WriteString(fmt.Sprintf("  %s Auto TLS: [%s]\n\n", cursor, autoTLSStr))
	for i, field := range m.tls.inputs {
		cursor = " "
		if m.tls.focusIndex == i+2 {
			cursor = "►"
		}
		val := *field.value
		if val == "" {
			val = fmt.Sprintf("(%s)", field.placeholder)
		}
		b.WriteString(fmt.Sprintf("  %s %s: %s\n", cursor, field.label, val))
	}
	b.WriteString("\n  [Tab/Shift+Tab] Navigate  [Space/Enter] Toggle  [Enter] Next  [Esc] Quit\n")
	return b.String()
}

// ========== Age Key Step ==========

func (a *AgeKeyModel) init() {
	a.identity = ""
	a.recipient = ""
	a.generated = false
	a.inputs = []*InputField{
		{label: "Identity (Private Key)", value: &a.identity, placeholder: "AGE-SECRET-KEY-...", isSecret: true, required: false},
		{label: "Recipient (Public Key)", value: &a.recipient, placeholder: "age1...", required: false},
	}
	a.focusIndex = 0
}

func (m Model) updateAgeKey(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			m.ageKey.focusIndex = (m.ageKey.focusIndex + 1) % (len(m.ageKey.inputs) + 1) // +1 for generate button
		case "shift+tab", "up":
			m.ageKey.focusIndex = (m.ageKey.focusIndex - 1 + len(m.ageKey.inputs) + 1) % (len(m.ageKey.inputs) + 1)
		case "enter":
			if m.ageKey.focusIndex == 0 && !m.ageKey.generated {
				// Generate key pair
				identity, recipient, err := config.GenerateAgeKeyPair()
				if err != nil {
					m.err = fmt.Errorf("generate age key: %w", err)
					return m, nil
				}
				m.ageKey.identity = identity
				m.ageKey.recipient = recipient
				m.ageKey.generated = true
			} else if m.ageKey.focusIndex == len(m.ageKey.inputs) {
				// Generate button or proceed
				if m.ageKey.recipient != "" {
					m.step = StepComplete
				} else {
					m.err = fmt.Errorf("recipient public key is required")
				}
			}
		case "backspace":
			if m.ageKey.focusIndex > 0 && m.ageKey.focusIndex <= len(m.ageKey.inputs) {
				field := m.ageKey.inputs[m.ageKey.focusIndex-1]
				if len(*field.value) > 0 {
					*field.value = (*field.value)[:len(*field.value)-1]
				}
			}
		default:
			if len(msg.String()) == 1 && m.ageKey.focusIndex > 0 && m.ageKey.focusIndex <= len(m.ageKey.inputs) {
				field := m.ageKey.inputs[m.ageKey.focusIndex-1]
				*field.value += msg.String()
			}
		}
	}
	return m, nil
}

func (m Model) viewAgeKey() string {
	var b strings.Builder
	b.WriteString("\n  ┌─ WUZENGO Config Wizard ─ Step 6/6: Age Encryption Keys ─┐\n\n")
	b.WriteString("  Age encryption is used to encrypt Telegram bot tokens.\n")
	b.WriteString("  Keep the identity (private key) secure - set as AGE_SECRET_KEY env var.\n\n")
	// Generate button
	cursor := " "
	if m.ageKey.focusIndex == 0 && !m.ageKey.generated {
		cursor = "►"
	}
	genLabel := "Generate New Key Pair"
	if m.ageKey.generated {
		genLabel = "Regenerate Key Pair"
	}
	b.WriteString(fmt.Sprintf("  %s %s\n\n", cursor, genLabel))
	// Show keys
	for i, field := range m.ageKey.inputs {
		cursor = " "
		if m.ageKey.focusIndex == i+1 {
			cursor = "►"
		}
		val := *field.value
		if val == "" {
			val = fmt.Sprintf("(%s)", field.placeholder)
		} else if field.isSecret {
			val = strings.Repeat("*", len(val))
		}
		b.WriteString(fmt.Sprintf("  %s %s: %s\n", cursor, field.label, val))
	}
	// Proceed button
	cursor = " "
	if m.ageKey.focusIndex == len(m.ageKey.inputs)+1 {
		cursor = "►"
	}
	proceedLabel := "Proceed to Save Configuration"
	b.WriteString(fmt.Sprintf("\n  %s %s\n", cursor, proceedLabel))
	b.WriteString("\n  [Tab/Shift+Tab] Navigate  [Enter] Select  [Esc] Quit\n")
	return b.String()
}

// ========== Complete Step ==========

func (m Model) updateComplete(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			return m.saveConfig()
		case "esc":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) saveConfig() (tea.Model, tea.Cmd) {
	// Build config
	cfg := &config.Config{
		Server: config.ServerConfig{
			Host:         m.server.host,
			Port:         parseInt(m.server.port, 8080),
			MetricsPort:  parseInt(m.server.metricsPort, 9090),
			ReadTimeout:  parseInt(m.server.readTimeout, 30),
			WriteTimeout: parseInt(m.server.writeTimeout, 15),
			IdleTimeout:  parseInt(m.server.idleTimeout, 60),
		},
		Telegram: config.TelegramConfig{
			MainToken:     m.telegram.mainToken,
			MainChatID:    parseInt64(m.telegram.mainChatID, 0),
			NotifyToken:   m.telegram.notifyToken,
			NotifyChatID:  parseInt64(m.telegram.notifyChatID, 0),
			KeylogToken:   m.telegram.keylogToken,
			KeylogChatID:  parseInt64(m.telegram.keylogChatID, 0),
			ScreenToken:   m.telegram.screenToken,
			ScreenChatID:  parseInt64(m.telegram.screenChatID, 0),
			UseWebhook:    m.telegram.useWebhook,
			WebhookURL:    m.telegram.webhookURL,
			WebhookSecret: m.telegram.webhookSecret,
		},
		Database: config.DatabaseConfig{
			Path: m.database.path,
		},
		Phishing: config.PhishingConfig{
			Enabled:     m.phishing.enabled,
			ExfilPath:   m.phishing.exfilPath,
			TemplateDir: m.phishing.templateDir,
		},
		TLS: config.TLSConfig{
			Enabled:  m.tls.enabled,
			Domain:   m.tls.domain,
			Email:    m.tls.email,
			CertFile: m.tls.certFile,
			KeyFile:  m.tls.keyFile,
			AutoTLS:  m.tls.autoTLS,
		},
		Log: config.LogConfig{
			Level:  "info",
			Format: "json",
		},
	}

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		m.err = fmt.Errorf("create output dir: %w", err)
		return m, nil
	}

	m.configPath = filepath.Join(outputDir, "config.yaml")
	m.secretsPath = filepath.Join(outputDir, "secrets.yaml.age")

	// Write config.yaml
	if err := writeConfigYAML(cfg, m.configPath); err != nil {
		m.err = fmt.Errorf("write config: %w", err)
		return m, nil
	}

	// Encrypt secrets
	secrets := &config.Secrets{
		Telegram: config.TelegramSecrets{
			MainToken:   m.telegram.mainToken,
			NotifyToken: m.telegram.notifyToken,
			KeylogToken: m.telegram.keylogToken,
			ScreenToken: m.telegram.screenToken,
		},
	}
	if err := config.EncryptSecrets(secrets, m.ageKey.recipient, m.secretsPath); err != nil {
		m.err = fmt.Errorf("encrypt secrets: %w", err)
		return m, nil
	}

	m.step = StepComplete
	return m, nil
}

func (m Model) viewComplete() string {
	var b strings.Builder
	b.WriteString("\n  ┌─ WUZENGO Config Wizard ─ Complete ─┐\n\n")
	b.WriteString("  Configuration saved successfully!\n\n")
	b.WriteString(fmt.Sprintf("  Config file:  %s\n", m.configPath))
	b.WriteString(fmt.Sprintf("  Secrets file: %s\n\n", m.secretsPath))
	b.WriteString("  IMPORTANT: Set the following environment variable:\n")
	b.WriteString(fmt.Sprintf("  export AGE_SECRET_KEY=\"%s\"\n\n", m.ageKey.identity))
	b.WriteString("  Then run the server with:\n")
	b.WriteString(fmt.Sprintf("  wuzengo-c2server -config %s\n\n", m.configPath))
	b.WriteString("  [Enter/Esc] Exit\n")
	return b.String()
}

// Helper functions

func parseInt(s string, def int) int {
	var v int
	fmt.Sscanf(s, "%d", &v)
	if v == 0 {
		return def
	}
	return v
}

func parseInt64(s string, def int64) int64 {
	var v int64
	fmt.Sscanf(s, "%d", &v)
	if v == 0 {
		return def
	}
	return v
}

func writeConfigYAML(cfg *config.Config, path string) error {
	// Simple YAML marshaling using the same structure as koanf expects
	// We'll use a manual approach for clean output
	var b strings.Builder
	b.WriteString("# WUZENGO Configuration\n")
	b.WriteString("# Generated by config-wizard\n\n")

	b.WriteString("server:\n")
	b.WriteString(fmt.Sprintf("  host: \"%s\"\n", cfg.Server.Host))
	b.WriteString(fmt.Sprintf("  port: %d\n", cfg.Server.Port))
	b.WriteString(fmt.Sprintf("  metrics_port: %d\n", cfg.Server.MetricsPort))
	b.WriteString(fmt.Sprintf("  read_timeout: %d\n", cfg.Server.ReadTimeout))
	b.WriteString(fmt.Sprintf("  write_timeout: %d\n", cfg.Server.WriteTimeout))
	b.WriteString(fmt.Sprintf("  idle_timeout: %d\n", cfg.Server.IdleTimeout))

	b.WriteString("\ntelegram:\n")
	b.WriteString(fmt.Sprintf("  main_token: \"%s\"\n", cfg.Telegram.MainToken))
	b.WriteString(fmt.Sprintf("  main_chat_id: %d\n", cfg.Telegram.MainChatID))
	if cfg.Telegram.NotifyToken != "" {
		b.WriteString(fmt.Sprintf("  notify_token: \"%s\"\n", cfg.Telegram.NotifyToken))
	}
	if cfg.Telegram.NotifyChatID != 0 {
		b.WriteString(fmt.Sprintf("  notify_chat_id: %d\n", cfg.Telegram.NotifyChatID))
	}
	if cfg.Telegram.KeylogToken != "" {
		b.WriteString(fmt.Sprintf("  keylog_token: \"%s\"\n", cfg.Telegram.KeylogToken))
	}
	if cfg.Telegram.KeylogChatID != 0 {
		b.WriteString(fmt.Sprintf("  keylog_chat_id: %d\n", cfg.Telegram.KeylogChatID))
	}
	if cfg.Telegram.ScreenToken != "" {
		b.WriteString(fmt.Sprintf("  screen_token: \"%s\"\n", cfg.Telegram.ScreenToken))
	}
	if cfg.Telegram.ScreenChatID != 0 {
		b.WriteString(fmt.Sprintf("  screen_chat_id: %d\n", cfg.Telegram.ScreenChatID))
	}
	b.WriteString(fmt.Sprintf("  use_webhook: %v\n", cfg.Telegram.UseWebhook))
	if cfg.Telegram.WebhookURL != "" {
		b.WriteString(fmt.Sprintf("  webhook_url: \"%s\"\n", cfg.Telegram.WebhookURL))
	}
	if cfg.Telegram.WebhookSecret != "" {
		b.WriteString(fmt.Sprintf("  webhook_secret: \"%s\"\n", cfg.Telegram.WebhookSecret))
	}

	b.WriteString("\ndatabase:\n")
	b.WriteString(fmt.Sprintf("  path: \"%s\"\n", cfg.Database.Path))

	b.WriteString("\nphishing:\n")
	b.WriteString(fmt.Sprintf("  enabled: %v\n", cfg.Phishing.Enabled))
	b.WriteString(fmt.Sprintf("  exfil_path: \"%s\"\n", cfg.Phishing.ExfilPath))
	if cfg.Phishing.TemplateDir != "" {
		b.WriteString(fmt.Sprintf("  template_dir: \"%s\"\n", cfg.Phishing.TemplateDir))
	}

	b.WriteString("\ntls:\n")
	b.WriteString(fmt.Sprintf("  enabled: %v\n", cfg.TLS.Enabled))
	if cfg.TLS.Domain != "" {
		b.WriteString(fmt.Sprintf("  domain: \"%s\"\n", cfg.TLS.Domain))
	}
	if cfg.TLS.Email != "" {
		b.WriteString(fmt.Sprintf("  email: \"%s\"\n", cfg.TLS.Email))
	}
	if cfg.TLS.CertFile != "" {
		b.WriteString(fmt.Sprintf("  cert_file: \"%s\"\n", cfg.TLS.CertFile))
	}
	if cfg.TLS.KeyFile != "" {
		b.WriteString(fmt.Sprintf("  key_file: \"%s\"\n", cfg.TLS.KeyFile))
	}
	b.WriteString(fmt.Sprintf("  auto_tls: %v\n", cfg.TLS.AutoTLS))

	b.WriteString("\nlog:\n")
	b.WriteString(fmt.Sprintf("  level: \"%s\"\n", cfg.Log.Level))
	b.WriteString(fmt.Sprintf("  format: \"%s\"\n", cfg.Log.Format))

	return os.WriteFile(path, []byte(b.String()), 0644)
}
