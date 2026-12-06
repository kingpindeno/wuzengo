// Package dashboard_test tests the dashboard template rendering.
package dashboard

import (
	"bytes"
	"context"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"wuzengo/pkg/models"
)

// MockRegistry implements Registry for testing.
type MockRegistry struct {
	devices []*models.Device
}

func (m *MockRegistry) ListDevices(ctx context.Context) ([]*models.Device, error) {
	return m.devices, nil
}

func TestDashboardTemplateRendering(t *testing.T) {
	// Initialize templates
	if err := initTemplates(); err != nil {
		t.Fatalf("Failed to init templates: %v", err)
	}

	// Create test devices
	devices := []*models.Device{
		{
			UUID:       "test-device-1",
			DeviceName: "Test Phone 1",
			Brand:      "Samsung",
			Model:      "Galaxy S23",
			OSVersion:  "14",
			SDKInt:     34,
			Battery:    85.5,
			Country:    "US",
			IP:         "192.168.1.100",
			Status:     "online",
			LastSeen:   1701907200,
		},
		{
			UUID:       "test-device-2",
			DeviceName: "Test Phone 2",
			Brand:      "Google",
			Model:      "Pixel 8",
			OSVersion:  "14",
			SDKInt:     34,
			Battery:    42.0,
			Country:    "DE",
			IP:         "10.0.0.50",
			Status:     "offline",
			LastSeen:   1701820800,
		},
	}

	reg := &MockRegistry{devices: devices}
	handler := HandleDashboardIndex(reg)

	// Create a Gin context with a proper request
	w := &responseRecorder{body: new(bytes.Buffer), header: make(http.Header)}
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/", nil)
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler(c)

	// Check response
	if w.code != 200 {
		t.Errorf("Expected status 200, got %d", w.code)
	}

	body := w.body.String()
	if body == "" {
		t.Error("Response body is empty")
	}

	// Check for expected content
	expectedContent := []string{
		"WUZEN PRO Dashboard",
		"Test Phone 1",
		"Test Phone 2",
		"Samsung Galaxy S23",
		"Google Pixel 8",
		"85.5%",
		"42%",
		"US",
		"DE",
		"192.168.1.100",
		"10.0.0.50",
		"Online",
		"Offline",
		"vncCanvas",
		"VNCClient",
	}

	for _, expected := range expectedContent {
		if !bytes.Contains(w.body.Bytes(), []byte(expected)) {
			t.Errorf("Expected content not found: %q", expected)
		}
	}

	t.Logf("Dashboard rendered successfully (%d bytes)", len(body))
}

func TestDashboardTemplateRenderingEmpty(t *testing.T) {
	if err := initTemplates(); err != nil {
		t.Fatalf("Failed to init templates: %v", err)
	}

	reg := &MockRegistry{devices: []*models.Device{}}
	handler := HandleDashboardIndex(reg)

	w := &responseRecorder{body: new(bytes.Buffer), header: make(http.Header)}
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/", nil)
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler(c)

	if w.code != 200 {
		t.Errorf("Expected status 200, got %d", w.code)
	}

	body := w.body.String()
	if !bytes.Contains(w.body.Bytes(), []byte("No devices connected")) {
		t.Error("Empty state message not found")
	}

	t.Logf("Empty dashboard rendered successfully (%d bytes)", len(body))
}

func TestFormatTime(t *testing.T) {
	tests := []struct {
		input    int64
		// Just verify it doesn't return "Never" for non-zero timestamps
		notNever bool
	}{
		{0, false},
		{1701907200, true},
	}

	for _, tt := range tests {
		result := formatTime(tt.input)
		if tt.input == 0 {
			if result != "Never" {
				t.Errorf("formatTime(0) = %q, want \"Never\"", result)
			}
		} else {
			if result == "Never" {
				t.Errorf("formatTime(%d) = \"Never\", want formatted time", tt.input)
			}
			// Verify it looks like a date/time
			if len(result) < 10 {
				t.Errorf("formatTime(%d) = %q, too short", tt.input, result)
			}
		}
	}
}

// responseRecorder is a simple http.ResponseWriter for testing.
type responseRecorder struct {
	body   *bytes.Buffer
	header http.Header
	code   int
}

func (r *responseRecorder) Header() http.Header {
	return r.header
}

func (r *responseRecorder) Write(data []byte) (int, error) {
	return r.body.Write(data)
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.code = statusCode
}