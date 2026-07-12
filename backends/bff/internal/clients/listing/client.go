package listing

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/transport/httpx"
)

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Material struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Image struct {
	ID  int    `json:"id"`
	URL string `json:"url"`
}

type SellerDetails struct {
	ID        string  `json:"id"`
	Email     *string `json:"email,omitempty"`
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
	Phone     *string `json:"phone,omitempty"`
	AvatarURL *string `json:"avatar_url,omitempty"`
}

type Listing struct {
	ID            string         `json:"id"`
	Title         string         `json:"title"`
	Description   string         `json:"description,omitempty"`
	Price         float64        `json:"price"`
	Condition     string         `json:"condition"`
	Seller        string         `json:"seller"`
	SellerDetails *SellerDetails `json:"seller_details,omitempty"`
	CategoryID    int            `json:"category_id"`
	MaterialID    int            `json:"material_id"`
	Category      Category       `json:"category"`
	Material      Material  `json:"material"`
	Images        []Image   `json:"images"`
	Location      string    `json:"location"`
	Badge         *string   `json:"badge"`
	BadgePosition *string   `json:"badgePosition"`
	Colour        *string   `json:"colour"`
	ListedDate    string    `json:"listedDate"`
	DeletedAt     *string   `json:"deleted_at"`
	UpdatedAt     *string   `json:"updated_at"`
}

type FileUpload struct {
	Filename string
	Reader   io.Reader
}

type Client interface {
	GetListings(ctx context.Context, skip int, limit int) ([]Listing, error)
	GetListingsBySeller(ctx context.Context, sellerID string, skip int, limit int) ([]Listing, error)
	GetMyListings(ctx context.Context, claims auth.Claims, skip int, limit int) ([]Listing, error)
	GetCategories(ctx context.Context) ([]Category, error)
	GetMaterials(ctx context.Context) ([]Material, error)
	GetListing(ctx context.Context, id string) (Listing, error)
	CreateListing(ctx context.Context, claims auth.Claims, listingData string, files []FileUpload) (Listing, error)
	UpdateListing(ctx context.Context, claims auth.Claims, id string, listingData string, files []FileUpload) (Listing, error)
	DeleteListing(ctx context.Context, claims auth.Claims, id string) (Listing, error)
	AddFavorite(ctx context.Context, claims auth.Claims, listingID string) (Listing, error)
	GetFavorites(ctx context.Context, claims auth.Claims) ([]Listing, error)
	RemoveFavorite(ctx context.Context, claims auth.Claims, listingID string) (Listing, error)
}

type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("listing service returned status %d: %s", e.StatusCode, e.Message)
}

type TokenProvider interface {
	TokenForAudience(ctx context.Context, audience string, user auth.Claims) (string, error)
}

type HTTPClient struct {
	baseURL       string
	audience      string
	tokenProvider TokenProvider
	client        *http.Client
}

func NewHTTPClient(baseURL string, audience string, provider TokenProvider, client *http.Client) *HTTPClient {
	if client == nil {
		client = http.DefaultClient
	}
	return &HTTPClient{
		baseURL:       strings.TrimRight(baseURL, "/"),
		audience:      strings.TrimSpace(audience),
		tokenProvider: provider,
		client:        client,
	}
}

func (c *HTTPClient) GetListings(ctx context.Context, skip int, limit int) ([]Listing, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "listings/")
	if err != nil {
		return nil, err
	}
	endpoint = fmt.Sprintf("%s?skip=%d&limit=%d", endpoint, skip, limit)

	req, err := httpx.NewJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	return httpx.DoJSON[[]Listing](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}

func (c *HTTPClient) GetListingsBySeller(ctx context.Context, sellerID string, skip int, limit int) ([]Listing, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "listings", "seller", sellerID)
	if err != nil {
		return nil, err
	}
	endpoint = fmt.Sprintf("%s?skip=%d&limit=%d", endpoint, skip, limit)

	req, err := httpx.NewJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	return httpx.DoJSON[[]Listing](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}

func (c *HTTPClient) GetMyListings(ctx context.Context, claims auth.Claims, skip int, limit int) ([]Listing, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "listings/me")
	if err != nil {
		return nil, err
	}
	endpoint = fmt.Sprintf("%s?skip=%d&limit=%d", endpoint, skip, limit)

	req, err := httpx.NewJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if err := c.addAuth(req, claims); err != nil {
		return nil, err
	}

	return httpx.DoJSON[[]Listing](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}

func (c *HTTPClient) GetCategories(ctx context.Context) ([]Category, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "listings/categories")
	if err != nil {
		return nil, err
	}

	req, err := httpx.NewJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	return httpx.DoJSON[[]Category](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}

func (c *HTTPClient) GetMaterials(ctx context.Context) ([]Material, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "listings/materials")
	if err != nil {
		return nil, err
	}

	req, err := httpx.NewJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	return httpx.DoJSON[[]Material](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}

func (c *HTTPClient) GetListing(ctx context.Context, id string) (Listing, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "listings", id)
	if err != nil {
		return Listing{}, err
	}

	req, err := httpx.NewJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Listing{}, err
	}

	return httpx.DoJSON[Listing](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}

func (c *HTTPClient) CreateListing(ctx context.Context, claims auth.Claims, listingData string, files []FileUpload) (Listing, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "listings/")
	if err != nil {
		return Listing{}, err
	}

	return c.doMultipartRequest(ctx, http.MethodPost, endpoint, claims, listingData, files)
}

func (c *HTTPClient) UpdateListing(ctx context.Context, claims auth.Claims, id string, listingData string, files []FileUpload) (Listing, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "listings", id)
	if err != nil {
		return Listing{}, err
	}

	return c.doMultipartRequest(ctx, http.MethodPut, endpoint, claims, listingData, files)
}

func (c *HTTPClient) DeleteListing(ctx context.Context, claims auth.Claims, id string) (Listing, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "listings", id)
	if err != nil {
		return Listing{}, err
	}

	req, err := httpx.NewJSONRequest(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return Listing{}, err
	}
	if err := c.addAuth(req, claims); err != nil {
		return Listing{}, err
	}

	return httpx.DoJSON[Listing](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}

func (c *HTTPClient) doMultipartRequest(ctx context.Context, method string, url string, claims auth.Claims, listingData string, files []FileUpload) (Listing, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	err := writer.WriteField("listing_data", listingData)
	if err != nil {
		return Listing{}, err
	}

	for _, file := range files {
		part, err := writer.CreateFormFile("images", file.Filename)
		if err != nil {
			return Listing{}, err
		}
		_, err = io.Copy(part, file.Reader)
		if err != nil {
			return Listing{}, err
		}
	}

	err = writer.Close()
	if err != nil {
		return Listing{}, err
	}

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return Listing{}, err
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	if err := c.addAuth(req, claims); err != nil {
		return Listing{}, err
	}

	return httpx.DoJSON[Listing](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}

func (c *HTTPClient) AddFavorite(ctx context.Context, claims auth.Claims, listingID string) (Listing, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "favorites", listingID)
	if err != nil {
		return Listing{}, err
	}

	req, err := httpx.NewJSONRequest(ctx, http.MethodPost, endpoint, nil)
	if err != nil {
		return Listing{}, err
	}
	if err := c.addAuth(req, claims); err != nil {
		return Listing{}, err
	}

	return httpx.DoJSON[Listing](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}

func (c *HTTPClient) GetFavorites(ctx context.Context, claims auth.Claims) ([]Listing, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "favorites/")
	if err != nil {
		return nil, err
	}

	req, err := httpx.NewJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if err := c.addAuth(req, claims); err != nil {
		return nil, err
	}

	return httpx.DoJSON[[]Listing](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}

func (c *HTTPClient) RemoveFavorite(ctx context.Context, claims auth.Claims, listingID string) (Listing, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "favorites", listingID)
	if err != nil {
		return Listing{}, err
	}

	req, err := httpx.NewJSONRequest(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return Listing{}, err
	}
	if err := c.addAuth(req, claims); err != nil {
		return Listing{}, err
	}

	return httpx.DoJSON[Listing](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}

func (c *HTTPClient) addAuth(req *http.Request, claims auth.Claims) error {
	if c.tokenProvider == nil {
		return fmt.Errorf("listing token provider is not configured")
	}
	token, err := c.tokenProvider.TokenForAudience(req.Context(), c.audience, claims)
	if err != nil {
		return fmt.Errorf("resolve service token: %w", err)
	}
	httpx.SetBearerToken(req, token)
	return nil
}
