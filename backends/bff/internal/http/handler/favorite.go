package handler

import (
	"net/http"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/listing"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"github.com/gin-gonic/gin"
)

type FavoriteHandler struct {
	listingClient listing.Client
}

func NewFavoriteHandler(listingClient listing.Client) *FavoriteHandler {
	return &FavoriteHandler{listingClient: listingClient}
}

func (h *FavoriteHandler) GetFavorites(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth claims"))
		return
	}

	listings, err := h.listingClient.GetFavorites(c.Request.Context(), claims)
	if err != nil {
		c.Error(err)
		return
	}

	previews := make([]ListingPreviewDTO, 0, len(listings))
	for _, l := range listings {
		img := ""
		if len(l.Images) > 0 {
			img = l.Images[0].URL
		}
		previews = append(previews, ListingPreviewDTO{
			ID:            l.ID,
			SellerID:      l.Seller,
			Title:         l.Title,
			Category:      l.Category.Name,
			Material:      l.Material.Name,
			Price:         l.Price,
			Image:         img,
			Badge:         l.Badge,
			BadgePosition: l.BadgePosition,
			ListedDate:    l.ListedDate,
			UpdatedAt:     l.UpdatedAt,
			DeletedAt:     l.DeletedAt,
		})
	}

	c.JSON(http.StatusOK, previews)
}

func (h *FavoriteHandler) AddFavorite(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth claims"))
		return
	}

	listingID := c.Param("id")
	if listingID == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "missing_id", "listing id is required"))
		return
	}

	lst, err := h.listingClient.AddFavorite(c.Request.Context(), claims, listingID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, mapToListingDTO(lst))
}

func (h *FavoriteHandler) RemoveFavorite(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth claims"))
		return
	}

	listingID := c.Param("id")
	if listingID == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "missing_id", "listing id is required"))
		return
	}

	lst, err := h.listingClient.RemoveFavorite(c.Request.Context(), claims, listingID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, mapToListingDTO(lst))
}
