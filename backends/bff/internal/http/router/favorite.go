package router

import (
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/listing"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"example.com/microfrontends-and-microservices/backends/bff/internal/http/handler"
	"example.com/microfrontends-and-microservices/backends/bff/internal/session"
	"github.com/gin-gonic/gin"
)

func registerFavoriteRoutes(router *gin.Engine, sessionManager *session.Manager, listingClient listing.Client) {
	favoriteHandler := handler.NewFavoriteHandler(listingClient)

	v1 := router.Group("/api/v1")
	favorites := v1.Group("/favorites")
	favorites.Use(httpcore.SessionAuthMiddleware(sessionManager))

	favorites.GET("/", favoriteHandler.GetFavorites)
	favorites.POST("/:id", httpcore.CSRFMiddleware(), favoriteHandler.AddFavorite)
	favorites.DELETE("/:id", httpcore.CSRFMiddleware(), favoriteHandler.RemoveFavorite)
}
