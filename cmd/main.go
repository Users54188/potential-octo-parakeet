package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cloudquantbot/config"
	"cloudquantbot/db"
	"cloudquantbot/http"
	"cloudquantbot/llm"
	"cloudquantbot/logger"
	"cloudquantbot/market"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	log, err := logger.Init(cfg.Logger.Level, cfg.Logger.Format, cfg.Logger.Output)
	if err != nil {
		return fmt.Errorf("failed to init logger: %w", err)
	}
	log.Info().Msg("Starting CloudQuantBot...")

	database, err := db.NewDatabase(cfg.DB.Path)
	if err != nil {
		return fmt.Errorf("failed to init database: %w", err)
	}
	defer database.Close()
	log.Info().Str("path", cfg.DB.Path).Msg("Database initialized")

	feed := market.NewFeed()

	aggregator := market.NewSinaAggregator(cfg.Symbols, feed)
	if err := aggregator.Start(context.Background()); err != nil {
		return fmt.Errorf("failed to start aggregator: %w", err)
	}
	log.Info().Int("symbols", len(cfg.Symbols)).Msg("Market aggregator started")

	analyzer := llm.NewDeepSeekAnalyzer(cfg.LLM.APIKey, cfg.LLM.Model, cfg.LLM.Timeout)
	log.Info().Str("model", cfg.LLM.Model).Msg("DeepSeek analyzer initialized")

	server := http.NewServer(aggregator, analyzer, feed)
	httpServer, err := http.StartHTTPServer(cfg.HTTP.Listen, server, cfg.HTTP.Timeout)
	if err != nil {
		return fmt.Errorf("failed to start HTTP server: %w", err)
	}
	log.Info().Str("addr", cfg.HTTP.Listen).Msg("HTTP server started")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan
	log.Info().Msg("Shutting down gracefully...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := aggregator.Stop(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Error stopping aggregator")
	}

	if err := http.ShutdownHTTPServer(httpServer, shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Error shutting down HTTP server")
	}

	log.Info().Msg("CloudQuantBot stopped successfully")
	return nil
}
