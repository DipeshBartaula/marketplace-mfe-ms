package router

import (
	"log/slog"

	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/listing"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	"example.com/microfrontends-and-microservices/backends/bff/internal/config"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"example.com/microfrontends-and-microservices/backends/bff/internal/oidcclient"
	"example.com/microfrontends-and-microservices/backends/bff/internal/session"
	"example.com/microfrontends-and-microservices/backends/bff/internal/zitadelassets"
	"example.com/microfrontends-and-microservices/backends/bff/internal/zitadeluser"
	"github.com/gin-gonic/gin"
)

type Dependencies struct {
	Config         config.Config
	Logger         *slog.Logger
	SessionManager *session.Manager
	ProfileClient  profile.Client
	ListingClient  listing.Client
	OIDCClient     *oidcclient.Client
	ZitadelUser    *zitadeluser.Client
	ZitadelAssets  *zitadelassets.Client
}

func NewRouter(deps Dependencies) *gin.Engine {
	router := gin.New()
	router.Use(
		httpcore.CORSMiddleware(deps.Config.AllowedOrigins),
		httpcore.RequestIDMiddleware(),
		httpcore.LoggingMiddleware(deps.Logger),
		httpcore.RecoveryMiddleware(),
		httpcore.ErrorMiddleware(),
	)

	registerHealthRoutes(router, deps.Config)
	registerAuthRoutes(router, deps)
	registerAccountRoutes(router, deps.SessionManager, deps.ProfileClient, deps.OIDCClient, deps.ZitadelUser, deps.ZitadelAssets, deps.Logger)
	registerListingRoutes(router, deps.SessionManager, deps.ListingClient)
	registerFavoriteRoutes(router, deps.SessionManager, deps.ListingClient)

	return router
}
