package handler

import (
	"net/http"
	"strings"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"github.com/gin-gonic/gin"
)

type AccountHandler struct {
	profileClient profile.Client
}

type AccountMeResponse struct {
	IsAuthenticated bool   `json:"isAuthenticated"`
	UserID          string `json:"userId"`
	Email           string `json:"email,omitempty"`
	DisplayName     string `json:"displayName,omitempty"`
	Scope           string `json:"scope,omitempty"`
}

func NewAccountHandler(profileClient profile.Client) *AccountHandler {
	return &AccountHandler{profileClient: profileClient}
}

func (h *AccountHandler) GetMe(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "missing_claims", "missing auth claims"))
		return
	}

	me, err := h.profileClient.GetMe(c.Request.Context(), claims)
	if err != nil {
		c.Error(err)
		return
	}
	email := strings.TrimSpace(me.Email)
	if email == "" {
		email = strings.TrimSpace(claims.Email)
	}
	displayName := strings.TrimSpace(me.DisplayName)
	if displayName == "" {
		displayName = strings.TrimSpace(claims.DisplayName)
	}

	c.JSON(http.StatusOK, AccountMeResponse{
		IsAuthenticated: true,
		UserID:          me.ID,
		Email:           email,
		DisplayName:     displayName,
		Scope:           claims.Scope,
	})
}

func (h *AccountHandler) PatchMe(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "missing_claims", "missing auth claims"))
		return
	}

	var req profile.UpdateMeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_request", "invalid JSON request body"))
		return
	}

	me, err := h.profileClient.UpdateMe(c.Request.Context(), claims, req)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, me)
}
