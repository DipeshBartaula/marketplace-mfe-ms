package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/chat"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/config"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/db"
	httpserver "example.com/microfrontends-and-microservices/backends/chat-service/internal/http/router"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	logger.Info("starting chat service configuration",
		"port", cfg.Port,
		"auth_mode", cfg.AuthMode,
		"database", cfg.DatabaseURL,
	)

	database, err := db.NewDatabase(cfg.DatabaseURL, logger)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	if err := database.InitSchema(); err != nil {
		logger.Error("failed to initialize schema", "error", err)
		os.Exit(1)
	}

	if err := database.SeedMockData(); err != nil {
		logger.Error("failed to seed mock data", "error", err)
		os.Exit(1)
	}

	verifier, err := auth.NewTokenVerifier(cfg.AuthMode, cfg.InternalJWTSecret, cfg.OIDCIssuerURL, cfg.OIDCAudience)
	if err != nil {
		logger.Error("failed to initialize token verifier", "error", err)
		os.Exit(1)
	}

	hub := chat.NewHub()
	go hub.Run()
	defer hub.Shutdown()

	router := httpserver.NewRouter(httpserver.Dependencies{
		Config:   cfg,
		Logger:   logger,
		Hub:      hub,
		Database: database,
		Verifier: verifier,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("starting chat service HTTP server", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server listener crashed", "error", err)
			os.Exit(1)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	logger.Info("shutdown signal received, closing server gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful server shutdown failed", "error", err)
	}

	logger.Info("chat service shutdown complete")
}
