package router

import (
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/listing"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"example.com/microfrontends-and-microservices/backends/bff/internal/http/handler"
	"example.com/microfrontends-and-microservices/backends/bff/internal/session"
	"github.com/gin-gonic/gin"
)

func registerListingRoutes(router *gin.Engine, sessionManager *session.Manager, listingClient listing.Client) {
	listingHandler := handler.NewListingHandler(listingClient)
	
	v1 := router.Group("/api/v1")
	listings := v1.Group("/listings")
	
	// Public routes
	listings.GET("/", listingHandler.GetListings)
	listings.GET("/seller/:id", listingHandler.GetSellerListings)
	listings.GET("/categories", listingHandler.GetCategories)
	listings.GET("/materials", listingHandler.GetMaterials)
	listings.GET("/:id", listingHandler.GetListing)
	
	// Protected routes
	protected := listings.Group("/")
	protected.Use(httpcore.SessionAuthMiddleware(sessionManager))
	
	protected.GET("/me", listingHandler.GetMyListings)
	protected.POST("/", httpcore.CSRFMiddleware(), listingHandler.CreateListing)
	protected.PUT("/:id", httpcore.CSRFMiddleware(), listingHandler.UpdateListing)
	protected.DELETE("/:id", httpcore.CSRFMiddleware(), listingHandler.DeleteListing)
}
