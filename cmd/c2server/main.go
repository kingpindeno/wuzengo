package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"wuzengo/internal/config"
	"wuzengo/internal/c2"
	"wuzengo/pkg/telemetry"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// Parse flags
	configPath := flag.String("config", "configs/config.yaml", "Path to config.yaml")
	flag.Parse()

	// Setup logging
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	// Load config
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	// Set log level
	level, _ := zerolog.ParseLevel(cfg.Log.Level)
	zerolog.SetGlobalLevel(level)

	// Init telemetry (Prometheus)
	telemetry.Init()

	// Initialize components
	reg, err := c2.NewRegistry(&cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to open registry")
	}
	defer reg.Close()

	bot, err := c2.NewTelegramBot(&cfg.Telegram, reg)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create telegram bot")
	}

	srv, err := c2.NewServer(cfg, reg, bot)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create server")
	}

	// Context with signal handling
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Start server (handles HTTP, metrics, and Telegram bot internally)
	go func() {
		if err := srv.Start(ctx); err != nil && ctx.Err() == nil {
			log.Error().Err(err).Msg("server stopped")
		}
	}()

	log.Info().Msg("wuzengo c2server started")

	// Wait for shutdown
	<-ctx.Done()
	log.Info().Msg("shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("server shutdown error")
	}
}
