package handler

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/listing"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/messages"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type MessagesHandler struct {
	listingClient  listing.Client
	messagesClient messages.Client
	logger         *slog.Logger
	upgrader       websocket.Upgrader
}

func NewMessagesHandler(listingClient listing.Client, messagesClient messages.Client) *MessagesHandler {
	return &MessagesHandler{
		listingClient:  listingClient,
		messagesClient: messagesClient,
		logger:         slog.Default(),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func (h *MessagesHandler) CreateConversation(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth claims"))
		return
	}

	var body struct {
		ListingID string `json:"listingId"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.ListingID) == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_request", "listingId is required"))
		return
	}

	lst, err := h.listingClient.GetListing(c.Request.Context(), body.ListingID)
	if err != nil {
		c.Error(err)
		return
	}

	if lst.Seller == claims.Subject {
		c.Error(httpcore.NewAPIError(http.StatusForbidden, "cannot_message_own_listing", "you cannot start a conversation on your own listing"))
		return
	}
	if lst.DeletedAt != nil {
		c.Error(httpcore.NewAPIError(http.StatusConflict, "listing_sold", "item is sold"))
		return
	}

	imageURL := ""
	if len(lst.Images) > 0 {
		imageURL = lst.Images[0].URL
	}

	summary, err := h.messagesClient.CreateOrGetConversation(c.Request.Context(), claims, messages.CreateConversationRequest{
		ListingID:         lst.ID,
		SellerID:          lst.Seller,
		ListingTitle:      lst.Title,
		ListingPrice:      lst.Price,
		ListingImageURL:   imageURL,
		BuyerDisplayName:  resolveBuyerDisplayName(claims),
		SellerDisplayName: resolveSellerDisplayName(lst),
	})
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, summary)
}

func (h *MessagesHandler) ListConversations(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth claims"))
		return
	}

	conversations, err := h.messagesClient.ListConversations(c.Request.Context(), claims)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, conversations)
}

func (h *MessagesHandler) GetMessages(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth claims"))
		return
	}

	conversationID := strings.TrimSpace(c.Param("id"))
	if conversationID == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "missing_id", "conversation id is required"))
		return
	}

	limit := 50
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	messagesResponse, err := h.messagesClient.GetMessages(c.Request.Context(), claims, conversationID, limit, strings.TrimSpace(c.Query("before")))
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, messagesResponse)
}

func (h *MessagesHandler) CreateMessage(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth claims"))
		return
	}

	conversationID := strings.TrimSpace(c.Param("id"))
	if conversationID == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "missing_id", "conversation id is required"))
		return
	}

	var body struct {
		Text string `json:"text"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Text) == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_request", "text is required"))
		return
	}

	listingID, found := h.findConversationListingID(c, claims, conversationID)
	if !found {
		return
	}
	if err := h.ensureListingAvailable(c, listingID); err != nil {
		c.Error(err)
		return
	}

	message, err := h.messagesClient.CreateMessage(c.Request.Context(), claims, conversationID, body.Text)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, message)
}

func (h *MessagesHandler) findConversationListingID(c *gin.Context, claims auth.Claims, conversationID string) (string, bool) {
	conversations, err := h.messagesClient.ListConversations(c.Request.Context(), claims)
	if err != nil {
		c.Error(err)
		return "", false
	}

	for _, conversation := range conversations {
		if strings.TrimSpace(conversation.ID) == conversationID {
			return strings.TrimSpace(conversation.ListingID), true
		}
	}

	c.Error(httpcore.NewAPIError(http.StatusNotFound, "conversation_not_found", "conversation not found"))
	return "", false
}

func (h *MessagesHandler) ensureListingAvailable(c *gin.Context, listingID string) error {
	lst, err := h.listingClient.GetListing(c.Request.Context(), listingID)
	if err != nil {
		return err
	}
	if lst.DeletedAt != nil {
		return httpcore.NewAPIError(http.StatusConflict, "listing_sold", "item is sold")
	}
	return nil
}

func (h *MessagesHandler) MarkRead(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth claims"))
		return
	}

	conversationID := strings.TrimSpace(c.Param("id"))
	if conversationID == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "missing_id", "conversation id is required"))
		return
	}

	summary, err := h.messagesClient.MarkRead(c.Request.Context(), claims, conversationID)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *MessagesHandler) Stream(c *gin.Context) {
	h.logger.Info("Stream handler called!", "remote_addr", c.Request.RemoteAddr)
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "unauthorized", "message": "missing auth claims"})
		return
	}

	upstreamConn, _, err := h.messagesClient.DialStream(c.Request.Context(), claims)
	if err != nil {
		h.logger.Error("failed to connect to upstream message stream", "error", err)
		c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{"code": "stream_unavailable", "message": "failed to connect to message stream"})
		return
	}
	defer upstreamConn.Close()

	clientConn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("failed to upgrade HTTP connection to stream websocket", "error", err)
		return
	}
	defer clientConn.Close()

	// Clear the HTTP Server Read/Write timeouts on the hijacked connection
	if err := clientConn.UnderlyingConn().SetDeadline(time.Time{}); err != nil {
		h.logger.Error("failed to clear connection deadline", "error", err)
		return
	}

	errc := make(chan error, 3)

	go relayWebsocketMessages(upstreamConn, clientConn, errc)
	go relayWebsocketMessages(clientConn, upstreamConn, errc)
	
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if err := clientConn.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second)); err != nil {
				errc <- err
				return
			}
		}
	}()

	<-errc
}

func relayWebsocketMessages(src *websocket.Conn, dst *websocket.Conn, errc chan<- error) {
	for {
		messageType, payload, err := src.ReadMessage()
		if err != nil {
			errc <- err
			return
		}
		if err := dst.WriteMessage(messageType, payload); err != nil {
			errc <- err
			return
		}
	}
}

func resolveBuyerDisplayName(claims auth.Claims) string {
	fullName := strings.TrimSpace(strings.Join([]string{
		strings.TrimSpace(claims.FirstName),
		strings.TrimSpace(claims.LastName),
	}, " "))
	return firstNonEmpty(
		claims.DisplayName,
		fullName,
		claims.Nickname,
		claims.Username,
		claims.Email,
		claims.Subject,
	)
}

func resolveSellerDisplayName(lst listing.Listing) string {
	if lst.SellerDetails != nil {
		first := strings.TrimSpace(valueOrEmpty(lst.SellerDetails.FirstName))
		last := strings.TrimSpace(valueOrEmpty(lst.SellerDetails.LastName))
		full := strings.TrimSpace(strings.Join([]string{first, last}, " "))
		if full != "" {
			return full
		}
		if email := strings.TrimSpace(valueOrEmpty(lst.SellerDetails.Email)); email != "" {
			return email
		}
	}
	return "Seller"
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
