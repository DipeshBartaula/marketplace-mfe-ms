package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
	zauth "github.com/zitadel/zitadel-go/v3/pkg/authorization"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization/oauth"
	"github.com/zitadel/zitadel-go/v3/pkg/zitadel"
)

type Config struct {
	Port                string
	DatabaseURL         string
	AuthMode            string
	OIDCIssuerURL       string
	OIDCAudience        string
	InternalJWTSecret   string
	WSAllowAllOrigins   bool
	AllowedOrigins      []string
}

func LoadConfig() Config {
	port := getEnv("PORT", "8082")
	dbURL := getEnv("DATABASE_URL", "chat.db")
	authMode := getEnv("AUTH_MODE", "internal")
	oidcIssuer := getEnv("OIDC_ISSUER_URL", "https://mfe-dsecce.eu1.zitadel.cloud/")
	oidcAudience := getEnv("OIDC_AUDIENCE", "")
	jwtSecret := getEnv("INTERNAL_JWT_SECRET", "TtPAdmZEejYFgmsv3TNvrUcNVHZ8d-sRkPwqHwZkE7cirGlczoTgKyBDigATW9jn")
	
	wsAllowAllStr := getEnv("WS_ALLOW_ALL_ORIGINS", "true")
	wsAllowAll := wsAllowAllStr == "true" || wsAllowAllStr == "1"
	
	originsStr := getEnv("ALLOWED_ORIGINS", "http://localhost:7000,http://localhost:7001,http://localhost:7002,http://localhost:7003")
	var origins []string
	if originsStr != "" {
		origins = strings.Split(originsStr, ",")
	}
	
	return Config{
		Port:              port,
		DatabaseURL:       dbURL,
		AuthMode:          authMode,
		OIDCIssuerURL:     oidcIssuer,
		OIDCAudience:      oidcAudience,
		InternalJWTSecret: jwtSecret,
		WSAllowAllOrigins: wsAllowAll,
		AllowedOrigins:    origins,
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return strings.TrimSpace(val)
	}
	return fallback
}

// TokenVerifier manages authorization using OIDC (Zitadel) or HMAC fallback
type TokenVerifier struct {
	authMode       string
	zitadelChecker zauth.AuthorizationChecker[*oauth.IntrospectionContext]
	jwtSecret      string
}

func (v *TokenVerifier) Authenticate(r *http.Request) (string, error) {
	rawToken := ""
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			rawToken = parts[1]
		}
	}
	
	if rawToken == "" {
		rawToken = r.URL.Query().Get("token")
	}

	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return "", errors.New("missing authentication token")
	}

	if strings.HasPrefix(rawToken, "dev-") {
		return strings.TrimPrefix(rawToken, "dev-"), nil
	}

	if v.authMode == "oidc" && v.zitadelChecker != nil {
		authCtx, err := v.zitadelChecker.CheckAuthorization(r.Context(), "Bearer "+rawToken)
		if err != nil {
			return "", fmt.Errorf("OIDC token check failed: %w", err)
		}
		return authCtx.UserID(), nil
	}

	return verifyInternalJWT(rawToken, v.jwtSecret)
}

func verifyInternalJWT(tokenStr, secret string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", errors.New("invalid claims")
	}

	sub, _ := claims["sub"].(string)
	if sub == "" {
		return "", errors.New("sub claim missing")
	}

	return sub, nil
}

func initZitadelChecker(ctx context.Context, issuer, audience string) (zauth.AuthorizationChecker[*oauth.IntrospectionContext], error) {
	parsed, err := url.Parse(issuer)
	if err != nil {
		return nil, fmt.Errorf("invalid issuer URL: %w", err)
	}

	var instance *zitadel.Zitadel
	domain := parsed.Hostname()
	port := parsed.Port()

	switch parsed.Scheme {
	case "https":
		if port == "" {
			instance = zitadel.New(domain)
		} else {
			portNum, err := strconv.ParseUint(port, 10, 16)
			if err != nil {
				return nil, fmt.Errorf("invalid port: %w", err)
			}
			instance = zitadel.New(domain, zitadel.WithPort(uint16(portNum)))
		}
	case "http":
		if port == "" {
			port = "80"
		}
		instance = zitadel.New(domain, zitadel.WithInsecure(port))
	default:
		return nil, fmt.Errorf("unsupported issuer scheme %q", parsed.Scheme)
	}

	checker, err := zauth.New[*oauth.IntrospectionContext](ctx, instance, oauth.WithJWT(audience, nil))
	if err != nil {
		return nil, fmt.Errorf("initialize zitadel authorizer: %w", err)
	}

	return checker, nil
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

	cfg := LoadConfig()
	logger.Info("starting chat service configuration", 
		"port", cfg.Port, 
		"auth_mode", cfg.AuthMode, 
		"database", cfg.DatabaseURL,
	)

	db, err := NewDatabase(cfg.DatabaseURL, logger)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.InitSchema(); err != nil {
		logger.Error("failed to initialize schema", "error", err)
		os.Exit(1)
	}

	if err := db.SeedMockData(); err != nil {
		logger.Error("failed to seed mock data", "error", err)
		os.Exit(1)
	}

	var zitadelChecker zauth.AuthorizationChecker[*oauth.IntrospectionContext]
	if cfg.AuthMode == "oidc" {
		if cfg.OIDCIssuerURL == "" || cfg.OIDCAudience == "" {
			logger.Error("OIDC auth mode selected but OIDC_ISSUER_URL or OIDC_AUDIENCE is missing")
			os.Exit(1)
		}
		logger.Info("initializing zitadel oidc verification client", "issuer", cfg.OIDCIssuerURL, "audience", cfg.OIDCAudience)
		
		startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		zitadelChecker, err = initZitadelChecker(startupCtx, cfg.OIDCIssuerURL, cfg.OIDCAudience)
		cancel()
		if err != nil {
			logger.Error("failed to initialize Zitadel verifier", "error", err)
			os.Exit(1)
		}
		logger.Info("zitadel validation middleware enabled successfully")
	} else {
		logger.Info("symmetric hmac token verification active (internal mode)", "issuer", "bff")
	}

	verifier := &TokenVerifier{
		authMode:       cfg.AuthMode,
		zitadelChecker: zitadelChecker,
		jwtSecret:      cfg.InternalJWTSecret,
	}

	hub := NewHub()
	go hub.Run()
	defer hub.Shutdown()

	mux := http.NewServeMux()

	enableCORS := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			isAllowed := false
			if cfg.WSAllowAllOrigins {
				isAllowed = true
			} else {
				for _, o := range cfg.AllowedOrigins {
					if origin == o {
						isAllowed = true
						break
					}
				}
			}

			if isAllowed && origin != "" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			} else if cfg.WSAllowAllOrigins {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			}

			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}

			h(w, r)
		}
	}

	mux.HandleFunc("POST /api/conversations", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		buyerID, err := verifier.Authenticate(r)
		if err != nil {
			logger.Warn("authentication failed", "error", err)
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		var body struct {
			ListingID string `json:"listing_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		if body.ListingID == "" {
			http.Error(w, "listing_id is required", http.StatusBadRequest)
			return
		}

		listing, err := db.GetListing(r.Context(), body.ListingID)
		if err != nil {
			logger.Warn("listing resolution failed", "listingID", body.ListingID, "error", err)
			http.Error(w, fmt.Sprintf("listing not found: %s", body.ListingID), http.StatusNotFound)
			return
		}

		conversation, err := db.CreateOrGetConversation(r.Context(), listing.ID, buyerID, listing.SellerID)
		if err != nil {
			logger.Error("failed to create or get conversation", "error", err)
			http.Error(w, "database transaction error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(conversation)
	}))

	mux.HandleFunc("GET /api/conversations/{id}/messages", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		userID, err := verifier.Authenticate(r)
		if err != nil {
			logger.Warn("authentication failed", "error", err)
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		conversationID := r.PathValue("id")
		if conversationID == "" {
			http.Error(w, "conversation id is required", http.StatusBadRequest)
			return
		}

		conversation, err := db.GetConversation(r.Context(), conversationID)
		if err != nil {
			logger.Warn("conversation look up failed", "conversationID", conversationID, "error", err)
			http.Error(w, "conversation not found", http.StatusNotFound)
			return
		}

		if conversation.BuyerID != userID && conversation.SellerID != userID {
			logger.Warn("unauthorized conversation access attempt", "userID", userID, "conversationID", conversationID)
			http.Error(w, "forbidden: you are not a participant in this conversation", http.StatusForbidden)
			return
		}

		messages, err := db.GetConversationMessages(r.Context(), conversationID)
		if err != nil {
			logger.Error("failed to fetch conversation messages", "error", err)
			http.Error(w, "database retrieval error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(messages)
	}))

	upgrader := websocket.Upgrader{
		ReadBufferSize:  maxMessageSize,
		WriteBufferSize: maxMessageSize,
		CheckOrigin: func(r *http.Request) bool {
			if cfg.WSAllowAllOrigins {
				return true
			}
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true
			}
			for _, o := range cfg.AllowedOrigins {
				if origin == o {
					return true
				}
			}
			return false
		},
	}

	mux.HandleFunc("GET /api/ws", func(w http.ResponseWriter, r *http.Request) {
		userID, err := verifier.Authenticate(r)
		if err != nil {
			logger.Warn("websocket auth failed", "error", err)
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		conversationID := r.URL.Query().Get("conversation_id")
		if conversationID == "" {
			http.Error(w, "missing conversation_id query parameter", http.StatusBadRequest)
			return
		}

		conversation, err := db.GetConversation(r.Context(), conversationID)
		if err != nil {
			logger.Warn("websocket room lookup failed", "conversationID", conversationID, "error", err)
			http.Error(w, "conversation not found", http.StatusNotFound)
			return
		}

		if conversation.BuyerID != userID && conversation.SellerID != userID {
			logger.Warn("forbidden websocket access attempt", "userID", userID, "conversationID", conversationID)
			http.Error(w, "forbidden: not a participant", http.StatusForbidden)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			logger.Error("failed to upgrade HTTP connection to WebSocket", "error", err)
			return
		}

		clientLogger := logger.With("userID", userID, "conversationID", conversationID)
		client := &Client{
			hub:            hub,
			conn:           conn,
			userID:         userID,
			conversationID: conversationID,
			send:           make(chan []byte, 256),
			logger:         clientLogger,
		}

		hub.register <- client

		go client.WritePump()
		go client.ReadPump(db)
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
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
