package messages

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/transport/httpx"
	"github.com/gorilla/websocket"
)

type ConversationSummary struct {
	ID                     string  `json:"id"`
	ListingID              string  `json:"listingId"`
	BuyerID                string  `json:"buyerId"`
	SellerID               string  `json:"sellerId"`
	ListingTitle           string  `json:"listingTitle"`
	ListingPrice           float64 `json:"listingPrice"`
	ListingImageURL        string  `json:"listingImageUrl"`
	CounterpartDisplayName string  `json:"counterpartDisplayName"`
	LastMessageText        string  `json:"lastMessageText"`
	LastMessageAt          string  `json:"lastMessageAt"`
	LastMessageSenderID    string  `json:"lastMessageSenderId"`
	UnreadCount            int     `json:"unreadCount"`
}

type Message struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversationId"`
	SenderID       string `json:"senderId"`
	Text           string `json:"text"`
	CreatedAt      string `json:"createdAt"`
}

type StreamEvent struct {
	Type             string              `json:"type"`
	Conversation     ConversationSummary `json:"conversation"`
	Message          *Message            `json:"message,omitempty"`
	TotalUnreadCount int                 `json:"totalUnreadCount"`
}

type CreateConversationRequest struct {
	ListingID         string  `json:"listing_id"`
	SellerID          string  `json:"seller_id"`
	ListingTitle      string  `json:"listing_title"`
	ListingPrice      float64 `json:"listing_price"`
	ListingImageURL   string  `json:"listing_image_url"`
	BuyerDisplayName  string  `json:"buyer_display_name"`
	SellerDisplayName string  `json:"seller_display_name"`
}

type CreateMessageRequest struct {
	Text string `json:"text"`
}

type Client interface {
	CreateOrGetConversation(ctx context.Context, claims auth.Claims, req CreateConversationRequest) (ConversationSummary, error)
	ListConversations(ctx context.Context, claims auth.Claims) ([]ConversationSummary, error)
	GetMessages(ctx context.Context, claims auth.Claims, conversationID string, limit int, before string) ([]Message, error)
	CreateMessage(ctx context.Context, claims auth.Claims, conversationID string, text string) (Message, error)
	MarkRead(ctx context.Context, claims auth.Claims, conversationID string) (ConversationSummary, error)
	DialStream(ctx context.Context, claims auth.Claims) (*websocket.Conn, *http.Response, error)
}

type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("chat service returned status %d: %s", e.StatusCode, e.Message)
}

type TokenProvider interface {
	TokenForAudience(ctx context.Context, audience string, user auth.Claims) (string, error)
}

type HTTPClient struct {
	baseURL       string
	audience      string
	tokenProvider TokenProvider
	client        *http.Client
	dialer        *websocket.Dialer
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
		dialer:        websocket.DefaultDialer,
	}
}

func (c *HTTPClient) CreateOrGetConversation(ctx context.Context, claims auth.Claims, body CreateConversationRequest) (ConversationSummary, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "api", "v1", "conversations")
	if err != nil {
		return ConversationSummary{}, err
	}
	req, err := httpx.NewJSONRequest(ctx, http.MethodPost, endpoint, body)
	if err != nil {
		return ConversationSummary{}, err
	}
	if err := c.addAuth(req, claims); err != nil {
		return ConversationSummary{}, err
	}
	return httpx.DoJSON[ConversationSummary](c.client, req, c.statusErr)
}

func (c *HTTPClient) ListConversations(ctx context.Context, claims auth.Claims) ([]ConversationSummary, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "api", "v1", "conversations")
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
	return httpx.DoJSON[[]ConversationSummary](c.client, req, c.statusErr)
}

func (c *HTTPClient) GetMessages(ctx context.Context, claims auth.Claims, conversationID string, limit int, before string) ([]Message, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "api", "v1", "conversations", conversationID, "messages")
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	if before != "" {
		query.Set("before", before)
	}
	if encoded := query.Encode(); encoded != "" {
		endpoint = endpoint + "?" + encoded
	}
	req, err := httpx.NewJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if err := c.addAuth(req, claims); err != nil {
		return nil, err
	}
	return httpx.DoJSON[[]Message](c.client, req, c.statusErr)
}

func (c *HTTPClient) CreateMessage(ctx context.Context, claims auth.Claims, conversationID string, text string) (Message, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "api", "v1", "conversations", conversationID, "messages")
	if err != nil {
		return Message{}, err
	}
	req, err := httpx.NewJSONRequest(ctx, http.MethodPost, endpoint, CreateMessageRequest{Text: text})
	if err != nil {
		return Message{}, err
	}
	if err := c.addAuth(req, claims); err != nil {
		return Message{}, err
	}
	return httpx.DoJSON[Message](c.client, req, c.statusErr)
}

func (c *HTTPClient) MarkRead(ctx context.Context, claims auth.Claims, conversationID string) (ConversationSummary, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "api", "v1", "conversations", conversationID, "read")
	if err != nil {
		return ConversationSummary{}, err
	}
	req, err := httpx.NewJSONRequest(ctx, http.MethodPost, endpoint, map[string]any{})
	if err != nil {
		return ConversationSummary{}, err
	}
	if err := c.addAuth(req, claims); err != nil {
		return ConversationSummary{}, err
	}
	return httpx.DoJSON[ConversationSummary](c.client, req, c.statusErr)
}

func (c *HTTPClient) DialStream(ctx context.Context, claims auth.Claims) (*websocket.Conn, *http.Response, error) {
	if c.tokenProvider == nil {
		return nil, nil, fmt.Errorf("chat token provider is not configured")
	}
	token, err := c.tokenProvider.TokenForAudience(ctx, c.audience, claims)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve service token: %w", err)
	}

	streamURL, err := toWebsocketURL(c.baseURL, "/api/stream")
	if err != nil {
		return nil, nil, err
	}

	header := http.Header{}
	header.Set("Authorization", "Bearer "+token)
	return c.dialer.DialContext(ctx, streamURL, header)
}

func (c *HTTPClient) addAuth(req *http.Request, claims auth.Claims) error {
	if c.tokenProvider == nil {
		return fmt.Errorf("chat token provider is not configured")
	}
	token, err := c.tokenProvider.TokenForAudience(req.Context(), c.audience, claims)
	if err != nil {
		return fmt.Errorf("resolve service token: %w", err)
	}
	httpx.SetBearerToken(req, token)
	return nil
}

func (c *HTTPClient) statusErr(statusCode int, message string) error {
	return &APIError{StatusCode: statusCode, Message: message}
}

func toWebsocketURL(baseURL string, path string) (string, error) {
	parsed, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil {
		return "", fmt.Errorf("parse chat base url: %w", err)
	}
	switch parsed.Scheme {
	case "http":
		parsed.Scheme = "ws"
	case "https":
		parsed.Scheme = "wss"
	default:
		return "", fmt.Errorf("unsupported chat base url scheme %q", parsed.Scheme)
	}

	joined, err := url.JoinPath(parsed.Path, path)
	if err != nil {
		return "", fmt.Errorf("join websocket path: %w", err)
	}
	parsed.Path = joined
	parsed.RawPath = ""
	return parsed.String(), nil
}
