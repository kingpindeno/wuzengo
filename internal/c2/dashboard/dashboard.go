// Package dashboard provides the web dashboard handler.
package dashboard

import (
	"context"
	"embed"
	"html/template"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"wuzengo/pkg/models"
)

//go:embed web/index.tmpl
//go:embed web/assets/vnc.js
var dashboardFS embed.FS

// dashboardTemplate is the parsed dashboard template.
var dashboardTemplate *template.Template

// initTemplates parses the embedded dashboard template.
func initTemplates() error {
	var err error
	dashboardTemplate, err = template.New("index.tmpl").Funcs(template.FuncMap{
		"formatTime": formatTime,
		"eq":         func(a, b interface{}) bool { return a == b },
		"ne":         func(a, b interface{}) bool { return a != b },
	}).ParseFS(dashboardFS, "web/index.tmpl")
	if err != nil {
		return err
	}
	log.Info().Msg("Dashboard template loaded successfully")
	return nil
}

// formatTime formats a Unix timestamp to a local time string.
func formatTime(timestamp int64) string {
	if timestamp == 0 {
		return "Never"
	}
	return time.Unix(timestamp, 0).Format("2006-01-02 15:04:05")
}

// DashboardData holds data passed to the dashboard template.
type DashboardData struct {
	Title   string
	Devices []*models.Device
}

// Registry interface for device listing (subset of c2.Registry).
type Registry interface {
	ListDevices(ctx context.Context) ([]*models.Device, error)
}

// HandleDashboardIndex handles GET / - renders the main dashboard.
func HandleDashboardIndex(reg Registry) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ensure templates are initialized
		if dashboardTemplate == nil {
			if err := initTemplates(); err != nil {
				log.Error().Err(err).Msg("Failed to initialize dashboard template")
				c.String(http.StatusInternalServerError, "Template initialization failed")
				return
			}
		}

		devices, err := reg.ListDevices(c.Request.Context())
		if err != nil {
			log.Error().Err(err).Msg("Failed to list devices")
			devices = []*models.Device{}
		}

		data := DashboardData{
			Title:   "WUZEN PRO Dashboard",
			Devices: devices,
		}

		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := dashboardTemplate.Execute(c.Writer, data); err != nil {
			log.Error().Err(err).Msg("Failed to execute dashboard template")
			c.String(http.StatusInternalServerError, "Template execution failed")
		}
	}
}

// HandleDashboardAssets serves embedded static assets (JS, CSS).
func HandleDashboardAssets() gin.HandlerFunc {
	return func(c *gin.Context) {
		filePath := c.Param("filepath")
		if filePath == "" {
			c.Status(http.StatusNotFound)
			return
		}

		// Security: prevent directory traversal
		if containsPathTraversal(filePath) {
			c.Status(http.StatusForbidden)
			return
		}

		data, err := dashboardFS.ReadFile("web/assets/" + filePath)
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}

		// Set content type based on extension
		contentType := getContentType(filePath)
		c.Header("Content-Type", contentType)
		c.Header("Cache-Control", "public, max-age=3600")
		c.Data(http.StatusOK, contentType, data)
	}
}

// containsPathTraversal checks for directory traversal attempts.
func containsPathTraversal(path string) bool {
	return len(path) >= 2 && (path[:2] == ".." || path[0] == '/' || path[len(path)-1] == '/')
}

// getContentType returns the MIME type for a file extension.
func getContentType(filename string) string {
	switch {
	case len(filename) >= 3 && filename[len(filename)-3:] == ".js":
		return "application/javascript; charset=utf-8"
	case len(filename) >= 4 && filename[len(filename)-4:] == ".css":
		return "text/css; charset=utf-8"
	case len(filename) >= 4 && filename[len(filename)-4:] == ".png":
		return "image/png"
	case len(filename) >= 4 && (filename[len(filename)-4:] == ".jpg" || filename[len(filename)-4:] == ".jpeg"):
		return "image/jpeg"
	case len(filename) >= 4 && filename[len(filename)-4:] == ".svg":
		return "image/svg+xml"
	case len(filename) >= 4 && filename[len(filename)-4:] == ".ico":
		return "image/x-icon"
	case len(filename) >= 4 && filename[len(filename)-4:] == ".woff":
		return "font/woff"
	case len(filename) >= 5 && filename[len(filename)-5:] == ".woff2":
		return "font/woff2"
	case len(filename) >= 4 && filename[len(filename)-4:] == ".ttf":
		return "font/ttf"
	default:
		return "application/octet-stream"
	}
}
