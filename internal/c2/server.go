package c2

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"wuzengo/internal/config"
)

// Server represents the C2 HTTP/WebSocket server.
type Server struct {
	config          *config.Config
	registry        Registry
	bot             BotInterface
	hub             *WSHub
	router          *gin.Engine
	metricsRouter   *gin.Engine
	httpSrv         *http.Server
	metricsSrv      *http.Server
	httpListener    net.Listener
	metricsListener net.Listener
}

// NewServer creates a new C2 server instance.
func NewServer(cfg *config.Config, reg Registry, bot BotInterface) (*Server, error) {
	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	// Main router
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	// Metrics router (separate)
	metricsRouter := gin.New()
	metricsRouter.Use(gin.Recovery())

	// WebSocket hub
	hub := NewWSHub(reg)

	s := &Server{
		config:        cfg,
		registry:      reg,
		bot:           bot,
		hub:           hub,
		router:        router,
		metricsRouter: metricsRouter,
	}

	// Setup routes
	s.setupRoutes()

	// Configure HTTP server
	s.httpSrv = &http.Server{
		Addr:         cfg.Server.Host + ":" + strconv.Itoa(cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.GetServerReadTimeout(),
		WriteTimeout: cfg.GetServerWriteTimeout(),
		IdleTimeout:  cfg.GetServerIdleTimeout(),
	}

	// Configure metrics server
	metricsAddr := cfg.Server.Host + ":" + strconv.Itoa(cfg.Server.MetricsPort)
	s.metricsSrv = &http.Server{
		Addr:         metricsAddr,
		Handler:      metricsRouter,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	return s, nil
}

// Start starts the HTTP and metrics servers.
func (s *Server) Start(ctx context.Context) error {
	// Create listeners
	httpListener, err := net.Listen("tcp", s.httpSrv.Addr)
	if err != nil {
		return fmt.Errorf("failed to listen on HTTP addr: %w", err)
	}
	s.httpListener = httpListener

	metricsListener, err := net.Listen("tcp", s.metricsSrv.Addr)
	if err != nil {
		return fmt.Errorf("failed to listen on metrics addr: %w", err)
	}
	s.metricsListener = metricsListener

	// Update server addresses to actual listener addresses
	s.httpSrv.Addr = httpListener.Addr().String()
	s.metricsSrv.Addr = metricsListener.Addr().String()

	// Start metrics server
	go func() {
		log.Info().Str("addr", s.metricsSrv.Addr).Msg("starting metrics server")
		if err := s.metricsSrv.Serve(metricsListener); err != nil && err != http.ErrServerClosed {
			log.Error().Err(err).Msg("metrics server error")
		}
	}()

	// Start main HTTP server
	go func() {
		log.Info().Str("addr", s.httpSrv.Addr).Msg("starting HTTP server")
		if err := s.httpSrv.Serve(httpListener); err != nil && err != http.ErrServerClosed {
			log.Error().Err(err).Msg("HTTP server error")
		}
	}()

	// Start Telegram bot polling
	go func() {
		if err := s.bot.StartPolling(ctx); err != nil && ctx.Err() == nil {
			log.Error().Err(err).Msg("telegram bot polling stopped")
		}
	}()

	// Start hub cleanup routine
	go s.hubCleanupLoop(ctx)

	// Wait for context cancellation
	<-ctx.Done()

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("HTTP server shutdown error")
	}

	if err := s.metricsSrv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("metrics server shutdown error")
	}

	return ctx.Err()
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.httpSrv.Shutdown(ctx); err != nil {
		return err
	}
	if err := s.metricsSrv.Shutdown(ctx); err != nil {
		return err
	}
	return nil
}

// hubCleanupLoop periodically cleans up stale WebSocket connections.
func (s *Server) hubCleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Cleanup logic could go here (e.g., remove disconnected clients)
			// For now, the ReadPump/WritePump handle cleanup on disconnect
		}
	}
}

// Router returns the main HTTP router (for testing).
func (s *Server) Router() *gin.Engine {
	return s.router
}

// MetricsRouter returns the metrics HTTP router.
func (s *Server) MetricsRouter() *gin.Engine {
	return s.metricsRouter
}

// Hub returns the WebSocket hub.
func (s *Server) Hub() *WSHub {
	return s.hub
}

// Registry returns the registry (for testing).
func (s *Server) Registry() Registry {
	return s.registry
}
