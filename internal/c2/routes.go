package c2

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"wuzengo/internal/c2/dashboard"
)

// setupRoutes registers all HTTP routes for the C2 server.
func (s *Server) setupRoutes() {
	// Legacy endpoints (compat with Node.js server)
	s.router.GET("/", dashboard.HandleDashboardIndex(s.registry))
	s.router.GET("/call", s.handleLegacyPoll)
	s.router.POST("/call", s.handleLegacyExfil)
	s.router.POST("/send", s.handleLegacyDashboardCommand)
	s.router.GET("/vnc", s.handleLegacyVNCSSE)
	s.router.POST("/vnc", s.handleLegacyVNCFrame)

	// Dashboard assets
	s.router.GET("/assets/*filepath", dashboard.HandleDashboardAssets())

	// New API v1 endpoints
	v1 := s.router.Group("/api/v1")
	{
		// Agent endpoints
		v1.GET("/agent/register", s.handleAgentRegister)
		v1.GET("/agent/commands", s.handleAgentCommandsWS)
		v1.POST("/agent/exfil", s.handleAgentExfil)
		v1.GET("/agent/vnc", s.handleAgentVNCWS)

		// Dashboard endpoints
		v1.POST("/dashboard/command", s.handleDashboardCommand)

		// Phishing endpoints
		v1.POST("/phish/exfil", s.handlePhishExfil)
	}

	// Health check
	s.router.GET("/healthz", s.handleHealth)

	// Metrics (served on separate port via metrics router)
	s.metricsRouter.GET("/metrics", gin.WrapH(promhttp.Handler()))
}
