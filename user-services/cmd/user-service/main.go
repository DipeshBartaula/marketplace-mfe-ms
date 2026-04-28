package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"user-service/internal/platform/config"
	userapp "user-service/internal/user/application"
	"user-service/internal/user/infrastructure/auth"
	"user-service/internal/user/infrastructure/persistence/sqlite"
	"user-service/internal/user/infrastructure/zitadel"
	userhttp "user-service/internal/user/interfaces/http"
)

func main() {
	cfg, err := config.FromEnv()
	if err != nil {
		log.Fatal(err)
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	verifier, err := auth.NewOIDCVerifier(rootCtx, auth.OIDCVerifierConfig{
		IssuerURL:       cfg.IssuerURL,
		Audience:        cfg.Audience,
		RefreshInterval: cfg.JWKSRefreshInterval,
		HTTPTimeout:     10 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}

	db, err := sqlite.Open(sqlite.Config{Path: cfg.SQLitePath})
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	userRepo := sqlite.NewUserRepository(db)
	if err := userRepo.Migrate(rootCtx); err != nil {
		log.Fatal(err)
	}

	zClient, err := zitadel.NewClient(rootCtx, zitadel.Config{
		IssuerURL:          cfg.IssuerURL,
		HTTPTimeout:        10 * time.Second,
		ServiceClientID:    cfg.ZitadelServiceClientID,
		ServiceSecret:      cfg.ZitadelServiceClientSecret,
		ServiceScopes:      cfg.ZitadelServiceScopes,
		ServiceTokenSkew:   10 * time.Second,
		DiscoveryCacheTTL:  10 * time.Minute,
		MaxResponseBodyLen: 32 << 10,
	})
	if err != nil {
		log.Fatal(err)
	}

	app := userapp.NewService(userapp.Deps{
		Users:        userRepo,
		Zitadel:      zClient,
		AdminEnabled: cfg.ZitadelServiceClientID != "" && cfg.ZitadelServiceClientSecret != "",
	})

	handler := userhttp.NewServer(userhttp.Deps{
		Verifier:     verifier,
		App:          app,
		AdminScope:   cfg.AdminScope,
		ServiceName:  "user-service",
		ServiceVer:   "v1",
		MaxBodyBytes: 1 << 20,
	})

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("user-service listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-rootCtx.Done():
		log.Printf("shutting down")
	case err := <-errCh:
		log.Printf("server error: %v", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
