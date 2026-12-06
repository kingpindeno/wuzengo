# Task 6 Brief: Main Entry Point (`cmd/c2server/main.go`)

**Plan:** docs/superpowers/plans/2026-12-05-wuzengo-c2server-rewrite.md
**Task:** 6 of 12
**Project:** WUZENGO C2 Server Rewrite
**Working Tree:** /home/kingpin/Documents/WUZEN0/wuzen_KE/wuzengo_source

---

## Requirements (verbatim from plan)

### Files to Create
- `cmd/c2server/main.go`

### Interfaces
- Consumes: `config.LoadConfig`, `c2.NewRegistry`, `c2.NewTelegramBot`, `c2.NewServer`
- Produces: Runnable binary with signal handling

### Steps (from plan)

1. **Step 1:** Implement `cmd/c2server/main.go`
2. **Step 2:** Build and verify binary runs
3. **Step 3:** Commit

### Implementation Details

```go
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
	reg, err := c2.NewRegistry(cfg.Database.Path)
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

	// Start Telegram bot polling
	go func() {
		if err := bot.StartPolling(ctx); err != nil && ctx.Err() == nil {
			log.Error().Err(err).Msg("telegram bot stopped")
		}
	}()

	// Start HTTP server
	go func() {
		if err := srv.Start(ctx); err != nil && ctx.Err() == nil {
			log.Error().Err(err).Msg("http server stopped")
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
```

### Global Constraints (from plan)
- Go version: 1.23+
- Single binary output: `CGO_ENABLED=0` for static Linux binary
- All comments and code in English only

---

## Test Requirements

- Binary builds successfully: `go build -o bin/c2server ./cmd/c2server`
- Binary runs with example config (will fail on missing secrets - expected)
- Graceful shutdown on SIGTERM/SIGINT

---

## Report Contract

Write full report to: `.superpowers/sdd/wuzengo-c2server/task-6-report.md`

Report must include:
- Status: DONE / DONE_WITH_CONCERNS / NEEDS_CONTEXT / BLOCKED
- Commits made (with SHAs)
- Test summary (which tests pass/fail)
- Any concerns or deviations from spec
- Files created/modified