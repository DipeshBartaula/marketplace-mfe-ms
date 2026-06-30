package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"example.com/microfrontends-and-microservices/backends/bff/internal/oidcclient"
	"example.com/microfrontends-and-microservices/backends/bff/internal/session"
	"github.com/gin-gonic/gin"
)

// maxAvatarBytes matches ZITADEL's user avatar upload limit (500 KiB).
const maxAvatarBytes int64 = 500 * 1024

type AccountHandler struct {
	profileClient  profile.Client
	oidcClient     *oidcclient.Client
	sessionManager *session.Manager
	logger         *slog.Logger
}

type AccountMeResponse struct {
	IsAuthenticated bool   `json:"isAuthenticated"`
	UserID          string `json:"userId"`
	Username        string `json:"username,omitempty"`
	Email           string `json:"email,omitempty"`
	FirstName       string `json:"firstName,omitempty"`
	LastName        string `json:"lastName,omitempty"`
	Nickname        string `json:"nickname,omitempty"`
	DisplayName     string `json:"displayName,omitempty"`
	Gender          string `json:"gender,omitempty"`
	Language        string `json:"language,omitempty"`
	Scope           string `json:"scope,omitempty"`
	AvatarURL       string `json:"avatarUrl,omitempty"`
}

func NewAccountHandler(profileClient profile.Client, oidcClient *oidcclient.Client, sessionManager *session.Manager, logger *slog.Logger) *AccountHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &AccountHandler{
		profileClient:  profileClient,
		oidcClient:     oidcClient,
		sessionManager: sessionManager,
		logger:         logger,
	}
}

func (h *AccountHandler) GetMe(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "missing_claims", "missing auth claims"))
		return
	}

	claims = h.refreshClaimsAccessToken(c, claims)

	me, err := h.profileClient.GetMe(c.Request.Context(), claims)
	if err != nil {
		c.Error(err)
		return
	}

	resp := accountMeFromProfile(me, claims)
	if h.sessionManager != nil && claims.SessionID != "" {
		_, _ = h.sessionManager.UpdateProfile(
			c.Request.Context(),
			claims.SessionID,
			resp.Username,
			resp.FirstName,
			resp.LastName,
			resp.Nickname,
			resp.DisplayName,
			resp.Gender,
			resp.Language,
			resp.Email,
		)
	}

	c.JSON(http.StatusOK, resp)
}

type UpdateAccountRequest struct {
	Username    string `json:"username"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	Nickname    string `json:"nickname"`
	DisplayName string `json:"displayName"`
	Gender      string `json:"gender"`
	Language    string `json:"language"`
}

func (h *AccountHandler) PatchMe(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "missing_claims", "missing auth claims"))
		return
	}

	var req UpdateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_request", "invalid JSON request body"))
		return
	}

	claims = h.refreshClaimsAccessToken(c, claims)

	me, err := h.profileClient.UpdateMe(c.Request.Context(), claims, profile.UpdateMeRequest{
		Username:    strings.TrimSpace(req.Username),
		FirstName:   strings.TrimSpace(req.FirstName),
		LastName:    strings.TrimSpace(req.LastName),
		Nickname:    strings.TrimSpace(req.Nickname),
		DisplayName: strings.TrimSpace(req.DisplayName),
		Gender:      strings.TrimSpace(req.Gender),
		Language:    strings.TrimSpace(req.Language),
	})
	if err != nil {
		c.Error(err)
		return
	}

	if h.sessionManager != nil {
		_, _ = h.sessionManager.UpdateProfile(
			c.Request.Context(),
			claims.SessionID,
			me.Username,
			me.FirstName,
			me.LastName,
			me.Nickname,
			me.DisplayName,
			me.Gender,
			me.Language,
			me.Email,
		)
	}

	c.JSON(http.StatusOK, accountMeFromProfile(me, claims))
}

func (h *AccountHandler) GetAvatar(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "missing_claims", "missing auth claims"))
		return
	}

	claims = h.refreshClaimsAccessToken(c, claims)

	avatar, err := h.profileClient.GetAvatar(c.Request.Context(), claims)
	if err != nil {
		h.mapAvatarError(c, err)
		return
	}
	defer avatar.Body.Close()

	c.Header("Cache-Control", "private, max-age=300")
	c.DataFromReader(http.StatusOK, -1, avatar.ContentType, avatar.Body, nil)
}

func (h *AccountHandler) PutAvatar(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "missing_claims", "missing auth claims"))
		return
	}

	if err := c.Request.ParseMultipartForm(2 << 20); err != nil {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_request", "failed to parse multipart form"))
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_request", "file is required"))
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_request", "failed to read uploaded file"))
		return
	}
	defer file.Close()

	claims = h.refreshClaimsAccessToken(c, claims)

	filename := strings.TrimSpace(fileHeader.Filename)
	if filename == "" {
		filename = "avatar"
	}
	if fileHeader.Size > maxAvatarBytes {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "avatar_too_large", "Profile photo must be 500 KB or smaller."))
		return
	}

	me, err := h.profileClient.UploadAvatar(c.Request.Context(), claims, filename, file)
	if err != nil {
		h.mapAvatarError(c, err)
		return
	}

	resp := accountMeFromProfile(me, claims)
	if resp.AvatarURL != "" {
		resp.AvatarURL = "/api/v1/account/me/avatar?v=" + fmt.Sprint(time.Now().Unix())
	}
	c.JSON(http.StatusOK, resp)
}

func (h *AccountHandler) refreshClaimsAccessToken(c *gin.Context, claims auth.Claims) auth.Claims {
	if h.oidcClient == nil || h.sessionManager == nil || strings.TrimSpace(claims.RefreshToken) == "" {
		return claims
	}

	tokens, err := h.oidcClient.Refresh(c.Request.Context(), claims.RefreshToken)
	if err != nil {
		return claims
	}

	updated, updateErr := h.sessionManager.UpdateTokens(c.Request.Context(), claims.SessionID, tokens.AccessToken, tokens.RefreshToken)
	if updateErr != nil {
		return claims
	}

	claims.AccessToken = updated.AccessToken
	claims.RefreshToken = updated.RefreshToken
	return claims
}

func accountMeFromProfile(me profile.Me, claims auth.Claims) AccountMeResponse {
	resp := AccountMeResponse{
		IsAuthenticated: true,
		UserID:          firstNonEmpty(me.ID, claims.Subject),
		Username:        firstNonEmpty(me.Username, claims.Username),
		Email:           firstNonEmpty(me.Email, claims.Email),
		FirstName:       firstNonEmpty(me.FirstName, claims.FirstName),
		LastName:        firstNonEmpty(me.LastName, claims.LastName),
		Nickname:        firstNonEmpty(me.Nickname, claims.Nickname),
		DisplayName:     firstNonEmpty(me.DisplayName, claims.DisplayName),
		Gender:          firstNonEmpty(me.Gender, claims.Gender),
		Language:        firstNonEmpty(me.Language, claims.Language),
		Scope:           claims.Scope,
	}
	if me.AvatarURL != "" {
		resp.AvatarURL = "/api/v1/account/me/avatar"
	}
	return resp
}

func (h *AccountHandler) mapAvatarError(c *gin.Context, err error) {
	if apiErr, ok := err.(*profile.APIError); ok {
		code := apiErr.Code
		if code == "" {
			code = "avatar_fetch_failed"
		}
		message := apiErr.Message
		if message == "" {
			message = "failed to load profile photo"
		}
		c.Error(httpcore.NewAPIError(apiErr.StatusCode, code, message))
		return
	}
	h.logger.Warn("profile avatar request failed", "request_id", c.GetString("request_id"), "error", err)
	c.Error(httpcore.NewAPIError(http.StatusBadGateway, "avatar_fetch_failed", "failed to load profile photo"))
}
