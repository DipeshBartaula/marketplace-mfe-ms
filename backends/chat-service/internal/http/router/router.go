package router

import (
	"log/slog"
	"net/http"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/chat"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/config"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/db"
)

type Dependencies struct {
	Config   config.Config
	Logger   *slog.Logger
	Hub      *chat.Hub
	Database *db.Database
	Verifier *auth.TokenVerifier
}

func NewRouter(deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	registerHealthRoutes(mux, deps.Config.Version)
	registerWebsocketRoutes(mux, deps)
	registerConversationsRoutes(mux, deps)
	registerMessagesRoutes(mux, deps)

	// Wrap in CORS middleware
	return enableCORS(mux, deps.Config)
}

func enableCORS(next http.Handler, cfg config.Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		isAllowed := false

		if cfg.AllowAllOrigins {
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
		} else if cfg.AllowAllOrigins {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
