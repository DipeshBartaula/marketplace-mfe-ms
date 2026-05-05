package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	"example.com/microfrontends-and-microservices/backends/bff/internal/config"
	httpserver "example.com/microfrontends-and-microservices/backends/bff/internal/http/router"
	"example.com/microfrontends-and-microservices/backends/bff/internal/oidc"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	httpClient := &http.Client{Timeout: cfg.HTTPClientTimeout}
	verifier, err := oidc.NewVerifier(context.Background(), cfg.OIDCIssuerURL, cfg.OIDCAudience, httpClient)
	if err != nil {
		logger.Error("failed to initialize OIDC verifier", "error", err)
		os.Exit(1)
	}

	profileClient := profile.NewHTTPClient(cfg.ProfileServiceBaseURL, httpClient)

	router := httpserver.NewRouter(httpserver.Dependencies{
		Config:        cfg,
		Logger:        logger,
		TokenVerifier: verifier,
		ProfileClient: profileClient,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("starting bff server", "addr", srv.Addr, "version", cfg.Version)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}

	logger.Info("server shutdown complete")
}
