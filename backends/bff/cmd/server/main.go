package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/listing"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	"example.com/microfrontends-and-microservices/backends/bff/internal/config"
	"example.com/microfrontends-and-microservices/backends/bff/internal/downstream"
	httpserver "example.com/microfrontends-and-microservices/backends/bff/internal/http/router"
	"example.com/microfrontends-and-microservices/backends/bff/internal/oidcclient"
	"example.com/microfrontends-and-microservices/backends/bff/internal/session"
	"example.com/microfrontends-and-microservices/backends/bff/internal/zitadelassets"
	"example.com/microfrontends-and-microservices/backends/bff/internal/zitadeluser"
	"github.com/redis/go-redis/v9"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	httpClient := &http.Client{Timeout: cfg.HTTPClientTimeout}
	oidcClient, err := oidcclient.New(
		cfg.OIDCIssuerURL,
		cfg.OIDCClientID,
		cfg.OIDCClientSecret,
		cfg.OIDCRedirectURL,
		cfg.OIDCPostLogoutRedirectURL,
		cfg.OIDCScope,
		cfg.OIDCTokenAuthMethod,
		cfg.OIDCPrivateKey,
		cfg.OIDCPrivateKeyID,
		cfg.OIDCStateSigningSecret,
		cfg.SessionCookieSecure,
		httpClient,
	)
	if err != nil {
		logger.Error("failed to initialize oidc client", "error", err)
		os.Exit(1)
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		logger.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}

	sessionManager := session.NewManager(
		session.NewRedisStore(redisClient),
		cfg.SessionIdleTTL,
		cfg.SessionAbsoluteTTL,
	)

	tokenProvider := downstream.NewTokenProvider(
		oidcClient,
		downstream.NewFallbackSigner(cfg.InternalJWTIssuer, cfg.InternalJWTSecret, 5*time.Minute),
	)

	profileClient := profile.NewHTTPClient(cfg.ProfileServiceBaseURL, cfg.ProfileServiceAudience, tokenProvider, httpClient)
	listingClient := listing.NewHTTPClient(cfg.ListingServiceBaseURL, "listing-service", tokenProvider, httpClient)
	zitadelUserClient := zitadeluser.New(cfg.ZitadelAPIBaseURL, cfg.ZitadelServiceUserPAT, httpClient)
	zitadelAssetsClient := zitadelassets.New(cfg.OIDCIssuerURL, httpClient)

	router := httpserver.NewRouter(httpserver.Dependencies{
		Config:         cfg,
		Logger:         logger,
		SessionManager: sessionManager,
		ProfileClient:  profileClient,
		ListingClient:  listingClient,
		OIDCClient:     oidcClient,
		ZitadelUser:    zitadelUserClient,
		ZitadelAssets:  zitadelAssetsClient,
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
