// Package testutils provides common test utilities for integration tests.
package testutils

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"wuzengo/internal/c2"
	"wuzengo/internal/config"
	"wuzengo/pkg/models"
)

// MockTelegramServer is a test HTTP server that mimics Telegram Bot API responses.
type MockTelegramServer struct {
	server       *httptest.Server
	mu           sync.Mutex
	messages     []TelegramMessage
	updates      []TelegramUpdate
	updateOffset int64
	forumTopics  map[string]int // name -> threadID
}

// TelegramMessage represents a message sent to Telegram.
type TelegramMessage struct {
	ChatID      int64  `json:"chat_id"`
	ThreadID    int    `json:"message_thread_id,omitempty"`
	Text        string `json:"text"`
	ParseMode   string `json:"parse_mode,omitempty"`
	ReplyMarkup any    `json:"reply_markup,omitempty"`
}

// TelegramUpdate represents a Telegram update.
type TelegramUpdate struct {
	UpdateID int64            `json:"update_id"`
	Message  *TelegramMessage `json:"message,omitempty"`
}

// TelegramResponse is the standard Telegram Bot API response.
type TelegramResponse struct {
	Ok          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	Description string          `json:"description,omitempty"`
}

// NewMockTelegramServer creates a new mock Telegram server.
func NewMockTelegramServer(t *testing.T) *MockTelegramServer {
	t.Helper()

	mts := &MockTelegramServer{
		messages:    make([]TelegramMessage, 0),
		updates:     make([]TelegramUpdate, 0),
		forumTopics: make(map[string]int),
	}

	router := gin.New()
	router.Use(gin.Recovery())

	// Handle getUpdates
	router.GET("/bot:token/getUpdates", mts.handleGetUpdates)
	router.POST("/bot:token/getUpdates", mts.handleGetUpdates)

	// Handle sendMessage
	router.POST("/bot:token/sendMessage", mts.handleSendMessage)

	// Handle sendLocation
	router.POST("/bot:token/sendLocation", mts.handleSendLocation)

	// Handle sendPhoto
	router.POST("/bot:token/sendPhoto", mts.handleSendPhoto)

	// Handle createForumTopic
	router.POST("/bot:token/createForumTopic", mts.handleCreateForumTopic)

	// Handle answerCallbackQuery (for inline keyboards)
	router.POST("/bot:token/answerCallbackQuery", mts.handleAnswerCallbackQuery)

	mts.server = httptest.NewServer(router)
	t.Cleanup(func() {
		mts.server.Close()
	})

	return mts
}

// URL returns the base URL of the mock server.
func (mts *MockTelegramServer) URL() string {
	return mts.server.URL
}

// Messages returns all messages sent to the mock server.
func (mts *MockTelegramServer) Messages() []TelegramMessage {
	mts.mu.Lock()
	defer mts.mu.Unlock()
	result := make([]TelegramMessage, len(mts.messages))
	copy(result, mts.messages)
	return result
}

// GetMessagesByChatID returns messages for a specific chat ID.
func (mts *MockTelegramServer) GetMessagesByChatID(chatID int64) []TelegramMessage {
	mts.mu.Lock()
	defer mts.mu.Unlock()
	var result []TelegramMessage
	for _, msg := range mts.messages {
		if msg.ChatID == chatID {
			result = append(result, msg)
		}
	}
	return result
}

// WaitForMessage waits for a message matching the predicate.
func (mts *MockTelegramServer) WaitForMessage(t *testing.T, timeout time.Duration, predicate func(TelegramMessage) bool) TelegramMessage {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		mts.mu.Lock()
		for _, msg := range mts.messages {
			if predicate(msg) {
				mts.mu.Unlock()
				return msg
			}
		}
		mts.mu.Unlock()
		time.Sleep(100 * time.Millisecond)
	}
	require.FailNow(t, "timeout waiting for message", "no message matched predicate within %v", timeout)
	return TelegramMessage{}
}

// InjectUpdate injects a fake update (e.g., user pressing a keyboard button).
func (mts *MockTelegramServer) InjectUpdate(t *testing.T, message TelegramMessage) {
	t.Helper()
	mts.mu.Lock()
	defer mts.mu.Unlock()
	mts.updateOffset++
	update := TelegramUpdate{
		UpdateID: mts.updateOffset,
		Message:  &message,
	}
	mts.updates = append(mts.updates, update)
}

func (mts *MockTelegramServer) handleGetUpdates(c *gin.Context) {
	mts.mu.Lock()
	defer mts.mu.Unlock()

	// Return all pending updates
	response := TelegramResponse{
		Ok:     true,
		Result: mustMarshalJSON(mts.updates),
	}
	// Clear updates after returning
	mts.updates = mts.updates[:0]
	c.JSON(http.StatusOK, response)
}

func (mts *MockTelegramServer) handleSendMessage(c *gin.Context) {
	var msg TelegramMessage
	if err := c.ShouldBindJSON(&msg); err != nil {
		c.JSON(http.StatusBadRequest, TelegramResponse{Ok: false, Description: err.Error()})
		return
	}
	mts.mu.Lock()
	mts.messages = append(mts.messages, msg)
	mts.mu.Unlock()
	c.JSON(http.StatusOK, TelegramResponse{Ok: true, Result: mustMarshalJSON(map[string]any{"message_id": len(mts.messages)})})
}

func (mts *MockTelegramServer) handleSendLocation(c *gin.Context) {
	var msg struct {
		ChatID   int64   `json:"chat_id"`
		Lat      float64 `json:"latitude"`
		Lon      float64 `json:"longitude"`
		ThreadID int     `json:"message_thread_id,omitempty"`
	}
	if err := c.ShouldBindJSON(&msg); err != nil {
		c.JSON(http.StatusBadRequest, TelegramResponse{Ok: false, Description: err.Error()})
		return
	}
	mts.mu.Lock()
	mts.messages = append(mts.messages, TelegramMessage{
		ChatID:   msg.ChatID,
		ThreadID: msg.ThreadID,
		Text:     fmt.Sprintf("Location: %.6f, %.6f", msg.Lat, msg.Lon),
	})
	mts.mu.Unlock()
	c.JSON(http.StatusOK, TelegramResponse{Ok: true, Result: mustMarshalJSON(map[string]any{"message_id": len(mts.messages)})})
}

func (mts *MockTelegramServer) handleSendPhoto(c *gin.Context) {
	// For multipart form, just acknowledge
	c.JSON(http.StatusOK, TelegramResponse{Ok: true, Result: mustMarshalJSON(map[string]any{"message_id": len(mts.messages) + 1})})
}

func (mts *MockTelegramServer) handleCreateForumTopic(c *gin.Context) {
	var req struct {
		ChatID int64  `json:"chat_id"`
		Name   string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, TelegramResponse{Ok: false, Description: err.Error()})
		return
	}
	mts.mu.Lock()
	threadID := len(mts.forumTopics) + 1
	mts.forumTopics[req.Name] = threadID
	mts.mu.Unlock()

	result := map[string]any{
		"message_thread_id": threadID,
		"chat": map[string]any{
			"id": req.ChatID,
		},
	}
	c.JSON(http.StatusOK, TelegramResponse{Ok: true, Result: mustMarshalJSON(result)})
}

func (mts *MockTelegramServer) handleAnswerCallbackQuery(c *gin.Context) {
	c.JSON(http.StatusOK, TelegramResponse{Ok: true, Result: mustMarshalJSON(true)})
}

func mustMarshalJSON(v any) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("failed to marshal JSON: %v", err))
	}
	return data
}

// TestConfig creates a test configuration with the mock Telegram server.
func TestConfig(t *testing.T, mockTelegram *MockTelegramServer) *config.Config {
	t.Helper()
	dbPath := t.TempDir()

	cfg := &config.Config{
		Server: config.ServerConfig{
			Host:         "0.0.0.0",
			Port:         0, // random port
			MetricsPort:  0, // random port
			ReadTimeout:  30,
			WriteTimeout: 15,
			IdleTimeout:  60,
		},
		Telegram: config.TelegramConfig{
			MainToken:    "test-token",
			MainChatID:   -100123456789,
			NotifyToken:  "notify-token",
			NotifyChatID: -100987654321,
			UseWebhook:   false,
		},
		Database: config.DatabaseConfig{
			Path: dbPath,
		},
		Phishing: config.PhishingConfig{
			Enabled:     true,
			ExfilPath:   "/api/v1/phish/exfil",
			TemplateDir: "",
		},
		TLS: config.TLSConfig{
			Enabled: false,
		},
		Log: config.LogConfig{
			Level:  "debug",
			Format: "console",
		},
	}
	return cfg
}

// StartTestServer creates and starts a C2 server for testing.
func StartTestServer(t *testing.T, cfg *config.Config) (*c2.Server, string, string) {
	t.Helper()

	reg, err := c2.NewRegistry(&cfg.Database)
	require.NoError(t, err)

	// We need to create a mock bot that uses our mock Telegram server
	// Since we can't easily inject the HTTP client into the telegram-bot-api library,
	// we'll create a custom mock bot for integration tests
	mockBot := NewMockTelegramBot(t, &cfg.Telegram, reg)

	srv, err := c2.NewServer(cfg, reg, mockBot)
	require.NoError(t, err)

	ctx := context.Background()
	go func() {
		if err := srv.Start(ctx); err != nil && ctx.Err() == nil {
			t.Logf("server stopped: %v", err)
		}
	}()

	// Wait for server to be ready
	time.Sleep(500 * time.Millisecond)

	httpAddr := fmt.Sprintf("http://%s:%d", cfg.Server.Host, cfg.Server.Port)
	metricsAddr := fmt.Sprintf("http://%s:%d", cfg.Server.Host, cfg.Server.MetricsPort)

	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			t.Logf("server shutdown error: %v", err)
		}
		reg.Close()
	})

	return srv, httpAddr, metricsAddr
}

// MockTelegramBot implements BotInterface for testing with a mock Telegram server.
type MockTelegramBot struct {
	config      *config.TelegramConfig
	registry    c2.Registry
	mu          sync.Mutex
	messages    []TelegramMessage
	forumTopics map[string]int
}

func NewMockTelegramBot(t *testing.T, cfg *config.TelegramConfig, reg c2.Registry) *MockTelegramBot {
	t.Helper()
	return &MockTelegramBot{
		config:      cfg,
		registry:    reg,
		messages:    make([]TelegramMessage, 0),
		forumTopics: make(map[string]int),
	}
}

func (m *MockTelegramBot) StartPolling(ctx context.Context) error {
	// No-op for mock
	<-ctx.Done()
	return ctx.Err()
}

func (m *MockTelegramBot) SendToMainGroup(text string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, TelegramMessage{
		ChatID: m.config.MainChatID,
		Text:   text,
	})
	return nil
}

func (m *MockTelegramBot) SendLocation(chatID int64, lat, lon float64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, TelegramMessage{
		ChatID: chatID,
		Text:   fmt.Sprintf("Location: %.6f, %.6f", lat, lon),
	})
	return nil
}

func (m *MockTelegramBot) SendPhoto(chatID int64, photo []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, TelegramMessage{
		ChatID: chatID,
		Text:   "[Photo]",
	})
	return nil
}

func (m *MockTelegramBot) CreateForumTopic(name string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id, ok := m.forumTopics[name]; ok {
		return id, nil
	}
	id := len(m.forumTopics) + 1
	m.forumTopics[name] = id
	return id, nil
}

func (m *MockTelegramBot) Config() *config.TelegramConfig {
	return m.config
}

// GetMessages returns all messages sent through this bot.
func (m *MockTelegramBot) GetMessages() []TelegramMessage {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]TelegramMessage, len(m.messages))
	copy(result, m.messages)
	return result
}

// WaitForMessage waits for a message matching the predicate.
func (m *MockTelegramBot) WaitForMessage(t *testing.T, timeout time.Duration, predicate func(TelegramMessage) bool) TelegramMessage {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		m.mu.Lock()
		for _, msg := range m.messages {
			if predicate(msg) {
				m.mu.Unlock()
				return msg
			}
		}
		m.mu.Unlock()
		time.Sleep(100 * time.Millisecond)
	}
	require.FailNow(t, "timeout waiting for message", "no message matched predicate within %v", timeout)
	return TelegramMessage{}
}

// BuildC2ServerBinary builds the c2server binary for integration testing.
func BuildC2ServerBinary(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()
	binaryPath := filepath.Join(tmpDir, "c2server")

	cmd := exec.Command("go", "build", "-tags=integration", "-o", binaryPath, "./cmd/c2server")
	cmd.Dir = getProjectRoot(t)
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "failed to build c2server: %s", output)

	return binaryPath
}

func getProjectRoot(t *testing.T) string {
	t.Helper()
	// Find the project root by looking for go.mod
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	require.FailNow(t, "could not find project root (go.mod)")
	return ""
}

// LegacyAgent simulates a legacy agent for E2E testing.
type LegacyAgent struct {
	deviceID string
	baseURL  string
	client   *http.Client
}

func NewLegacyAgent(baseURL, deviceID string) *LegacyAgent {
	return &LegacyAgent{
		deviceID: deviceID,
		baseURL:  strings.TrimSuffix(baseURL, "/"),
		client:   &http.Client{Timeout: 10 * time.Second},
	}
}

// Register sends a registration exfil (type "ac").
func (a *LegacyAgent) Register(t *testing.T, device models.Device) {
	t.Helper()
	deviceJSON, err := json.Marshal(device)
	require.NoError(t, err)

	exfil := models.ExfilData{
		DeviceID: a.deviceID,
		Type:     models.ExfilRegNew,
		Data:     string(deviceJSON),
	}
	a.postExfil(t, exfil)
}

// Poll performs a long-poll request (GET /call?id=...).
func (a *LegacyAgent) Poll(t *testing.T) (*models.Command, error) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/call?id=%s", a.baseURL, a.deviceID), nil)
	require.NoError(t, err)

	resp, err := a.client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var cmd models.Command
		if err := json.NewDecoder(resp.Body).Decode(&cmd); err == nil {
			if cmd.ID != "" {
				return &cmd, nil
			}
		}
	}
	return nil, fmt.Errorf("no command or error: %d", resp.StatusCode)
}

// Exfil sends an exfiltration request (POST /call).
func (a *LegacyAgent) Exfil(t *testing.T, exfilType models.ExfilType, data string) {
	t.Helper()
	exfil := models.ExfilData{
		DeviceID: a.deviceID,
		Type:     exfilType,
		Data:     data,
	}
	a.postExfil(t, exfil)
}

func (a *LegacyAgent) postExfil(t *testing.T, exfil models.ExfilData) {
	t.Helper()
	body, err := json.Marshal(exfil)
	require.NoError(t, err)

	req, err := http.NewRequest(http.MethodPost, a.baseURL+"/call", strings.NewReader(string(body)))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]bool
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	require.True(t, result["success"])
}

// DashboardClient simulates the dashboard sending commands.
type DashboardClient struct {
	baseURL string
	client  *http.Client
}

func NewDashboardClient(baseURL string) *DashboardClient {
	return &DashboardClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// SendCommand sends a command to a device via the legacy /send endpoint.
func (d *DashboardClient) SendCommand(t *testing.T, deviceID, message string) {
	t.Helper()
	body := map[string]string{
		"id":      deviceID,
		"message": message,
	}
	bodyJSON, err := json.Marshal(body)
	require.NoError(t, err)

	req, err := http.NewRequest(http.MethodPost, d.baseURL+"/send", strings.NewReader(string(bodyJSON)))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]bool
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	require.True(t, result["success"])
}
