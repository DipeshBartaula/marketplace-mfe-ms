package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"example.com/microfrontends-and-microservices/backends/profile-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/config"
	httpserver "example.com/microfrontends-and-microservices/backends/profile-service/internal/http"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/oidc"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/profile"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/token"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/zitadelassets"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/zitadeluser"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	var verifier auth.TokenVerifier
	switch strings.ToLower(cfg.AuthMode) {
	case "oidc":
		verifier, err = oidc.NewVerifier(context.Background(), cfg.OIDCIssuerURL, cfg.OIDCAudience, nil)
	case "internal":
		verifier, err = token.NewVerifier(cfg.InternalJWTIssuer, cfg.InternalJWTAudience, cfg.InternalJWTSecret)
	default:
		err = errUnsupportedMode(cfg.AuthMode)
	}
	if err != nil {
		logger.Error("failed to initialize token verifier", "error", err)
		os.Exit(1)
	}

	httpClient := &http.Client{Timeout: 10 * time.Second}
	userClient := zitadeluser.New(cfg.ZitadelAPIBaseURL, cfg.ZitadelServiceUserPAT, httpClient)
	userInfoClient := oidc.NewUserInfoClient(cfg.OIDCIssuerURL, httpClient)
	assetsClient := zitadelassets.New(cfg.OIDCIssuerURL, httpClient)

	var store profile.Store
	if userClient.Enabled() || userInfoClient.Enabled() {
		store = profile.NewZitadelStore(userClient, userInfoClient, assetsClient.Enabled())
	} else {
		logger.Warn("Zitadel not configured; using in-memory profile store")
		store = profile.NewMemoryStore()
	}

	router := httpserver.NewRouter(httpserver.Dependencies{
		Config:        cfg,
		Logger:        logger,
		TokenVerifier: verifier,
		ProfileStore:  store,
		ZitadelAssets: assetsClient,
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
		logger.Info("starting profile-service", "addr", srv.Addr, "version", cfg.Version)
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

type unsupportedModeError string

func (e unsupportedModeError) Error() string {
	return "unsupported auth mode: " + string(e)
}

func errUnsupportedMode(mode string) error {
	return unsupportedModeError(mode)
}
