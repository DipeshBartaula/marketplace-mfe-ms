package handler

import (
	"net/http"
	"strconv"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/listing"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"github.com/gin-gonic/gin"
)

type ListingHandler struct {
	listingClient listing.Client
}

func NewListingHandler(listingClient listing.Client) *ListingHandler {
	return &ListingHandler{listingClient: listingClient}
}

func (h *ListingHandler) GetListings(c *gin.Context) {
	skipStr := c.DefaultQuery("skip", "0")
	limitStr := c.DefaultQuery("limit", "100")
	
	skip, _ := strconv.Atoi(skipStr)
	limit, _ := strconv.Atoi(limitStr)

	listings, err := h.listingClient.GetListings(c.Request.Context(), skip, limit)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, listings)
}

func (h *ListingHandler) GetListing(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "missing_id", "listing id is required"))
		return
	}

	lst, err := h.listingClient.GetListing(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, lst)
}

func (h *ListingHandler) CreateListing(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth claims"))
		return
	}

	// Parse multipart form
	if err := c.Request.ParseMultipartForm(10 << 20); err != nil { // 10 MB limit
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_request", "failed to parse multipart form"))
		return
	}

	listingData := c.Request.FormValue("listing_data")
	if listingData == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_request", "listing_data is required"))
		return
	}

	var files []listing.FileUpload
	multipartForm := c.Request.MultipartForm
	if multipartForm != nil {
		fileHeaders := multipartForm.File["images"]
		for _, header := range fileHeaders {
			file, err := header.Open()
			if err != nil {
				continue
			}
			defer file.Close()
			files = append(files, listing.FileUpload{
				Filename: header.Filename,
				Reader:   file,
			})
		}
	}

	lst, err := h.listingClient.CreateListing(c.Request.Context(), claims, listingData, files)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, lst)
}

func (h *ListingHandler) UpdateListing(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth claims"))
		return
	}

	id := c.Param("id")
	if id == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "missing_id", "listing id is required"))
		return
	}

	// Parse multipart form
	if err := c.Request.ParseMultipartForm(10 << 20); err != nil { // 10 MB limit
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_request", "failed to parse multipart form"))
		return
	}

	listingData := c.Request.FormValue("listing_data")
	if listingData == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_request", "listing_data is required"))
		return
	}

	var files []listing.FileUpload
	multipartForm := c.Request.MultipartForm
	if multipartForm != nil {
		fileHeaders := multipartForm.File["images"]
		for _, header := range fileHeaders {
			file, err := header.Open()
			if err != nil {
				continue
			}
			defer file.Close()
			files = append(files, listing.FileUpload{
				Filename: header.Filename,
				Reader:   file,
			})
		}
	}

	lst, err := h.listingClient.UpdateListing(c.Request.Context(), claims, id, listingData, files)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, lst)
}

func (h *ListingHandler) DeleteListing(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth claims"))
		return
	}

	id := c.Param("id")
	if id == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "missing_id", "listing id is required"))
		return
	}

	lst, err := h.listingClient.DeleteListing(c.Request.Context(), claims, id)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, lst)
}
