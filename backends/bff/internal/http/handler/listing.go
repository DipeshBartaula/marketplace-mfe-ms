package handler

import (
	"net/http"
	"strconv"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/listing"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"github.com/gin-gonic/gin"
)

type ListingPreviewDTO struct {
	ID            string  `json:"id"`
	SellerID      string  `json:"sellerId"`
	Title         string  `json:"title"`
	Category      string  `json:"category"`
	Material      string  `json:"material"`
	Price         float64 `json:"price"`
	Image         string  `json:"image"`
	Badge         *string `json:"badge,omitempty"`
	BadgePosition *string `json:"badgePosition,omitempty"`
	ListedDate    string  `json:"listedDate"`
	UpdatedAt     *string `json:"updated_at,omitempty"`
	DeletedAt     *string `json:"deleted_at,omitempty"`
}

type SellerDetailsDTO struct {
	ID        string  `json:"id"`
	Email     *string `json:"email,omitempty"`
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
	Phone     *string `json:"phone,omitempty"`
	AvatarURL *string `json:"avatar_url,omitempty"`
}

type ListingDTO struct {
	ID            string            `json:"id"`
	CategoryID    int               `json:"categoryId"`
	Category      string            `json:"category"`
	MaterialID    int               `json:"materialId"`
	Material      string            `json:"material"`
	Title         string            `json:"title"`
	Price         float64           `json:"price"`
	Condition     string            `json:"condition"`
	Description   string            `json:"description,omitempty"`
	Location      string            `json:"location"`
	ListedDate    string            `json:"listedDate"`
	Images        []string          `json:"images"`
	Seller        string            `json:"seller"`
	SellerDetails *SellerDetailsDTO `json:"seller_details,omitempty"`
	Badge         *string           `json:"badge,omitempty"`
	BadgePosition *string           `json:"badgePosition,omitempty"`
	Colour        *string           `json:"colour,omitempty"`
	UpdatedAt     *string           `json:"updated_at,omitempty"`
	DeletedAt     *string           `json:"deleted_at,omitempty"`
}

type ListingHandler struct {
	listingClient listing.Client
}

func NewListingHandler(listingClient listing.Client) *ListingHandler {
	return &ListingHandler{listingClient: listingClient}
}

func mapToListingDTO(lst listing.Listing) ListingDTO {
	images := make([]string, 0, len(lst.Images))
	for _, img := range lst.Images {
		images = append(images, img.URL)
	}

	var sellerDetails *SellerDetailsDTO
	if lst.SellerDetails != nil {
		sellerDetails = &SellerDetailsDTO{
			ID:        lst.SellerDetails.ID,
			Email:     lst.SellerDetails.Email,
			FirstName: lst.SellerDetails.FirstName,
			LastName:  lst.SellerDetails.LastName,
			Phone:     lst.SellerDetails.Phone,
			AvatarURL: lst.SellerDetails.AvatarURL,
		}
	}

	return ListingDTO{
		ID:            lst.ID,
		CategoryID:    lst.CategoryID,
		Category:      lst.Category.Name,
		MaterialID:    lst.MaterialID,
		Material:      lst.Material.Name,
		Title:         lst.Title,
		Price:         lst.Price,
		Condition:     lst.Condition,
		Description:   lst.Description,
		Location:      lst.Location,
		ListedDate:    lst.ListedDate,
		Images:        images,
		Seller:        lst.Seller,
		SellerDetails: sellerDetails,
		Badge:         lst.Badge,
		BadgePosition: lst.BadgePosition,
		Colour:        lst.Colour,
		UpdatedAt:     lst.UpdatedAt,
		DeletedAt:     lst.DeletedAt,
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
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

func (h *ListingHandler) GetSellerListings(c *gin.Context) {
	sellerID := c.Param("id")
	if sellerID == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "missing_id", "seller id is required"))
		return
	}

	skipStr := c.DefaultQuery("skip", "0")
	limitStr := c.DefaultQuery("limit", "100")

	skip, _ := strconv.Atoi(skipStr)
	limit, _ := strconv.Atoi(limitStr)

	listings, err := h.listingClient.GetListingsBySeller(c.Request.Context(), sellerID, skip, limit)
	if err != nil {
		c.Error(err)
		return
	}

	sellerListings := make([]ListingDTO, 0, len(listings))
	for _, l := range listings {
		sellerListings = append(sellerListings, mapToListingDTO(l))
	}

	c.JSON(http.StatusOK, sellerListings)
}

func (h *ListingHandler) GetMyListings(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth claims"))
		return
	}

	skipStr := c.DefaultQuery("skip", "0")
	limitStr := c.DefaultQuery("limit", "100")

	skip, _ := strconv.Atoi(skipStr)
	limit, _ := strconv.Atoi(limitStr)

	listings, err := h.listingClient.GetMyListings(c.Request.Context(), claims, skip, limit)
	if err != nil {
		c.Error(err)
		return
	}

	myListings := make([]ListingDTO, 0, len(listings))
	for _, l := range listings {
		myListings = append(myListings, mapToListingDTO(l))
	}

	c.JSON(http.StatusOK, myListings)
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

	c.JSON(http.StatusOK, mapToListingDTO(lst))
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

	c.JSON(http.StatusCreated, mapToListingDTO(lst))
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

	c.JSON(http.StatusOK, mapToListingDTO(lst))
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

	c.JSON(http.StatusOK, mapToListingDTO(lst))
}

func (h *ListingHandler) GetCategories(c *gin.Context) {
	categories, err := h.listingClient.GetCategories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch categories"})
		return
	}
	c.JSON(http.StatusOK, categories)
}

func (h *ListingHandler) GetMaterials(c *gin.Context) {
	materials, err := h.listingClient.GetMaterials(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch materials"})
		return
	}
	c.JSON(http.StatusOK, materials)
}
