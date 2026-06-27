package handler

import (
	"context"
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
	"example.com/microfrontends-and-microservices/backends/bff/internal/zitadelassets"
	"example.com/microfrontends-and-microservices/backends/bff/internal/zitadeluser"
	"github.com/gin-gonic/gin"
)

type AccountHandler struct {
	profileClient   profile.Client
	oidcClient      *oidcclient.Client
	zitadelUser     *zitadeluser.Client
	zitadelAssets   *zitadelassets.Client
	sessionManager  *session.Manager
	logger          *slog.Logger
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

func NewAccountHandler(profileClient profile.Client, oidcClient *oidcclient.Client, zitadelUser *zitadeluser.Client, zitadelAssets *zitadelassets.Client, sessionManager *session.Manager, logger *slog.Logger) *AccountHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &AccountHandler{
		profileClient:  profileClient,
		oidcClient:     oidcClient,
		zitadelUser:    zitadelUser,
		zitadelAssets:  zitadelAssets,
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

	me, err := h.profileClient.GetMe(c.Request.Context(), claims)
	if err != nil {
		c.Error(err)
		return
	}

	resp := accountMeFromClaims(claims)
	resp.UserID = me.ID
	resp.Email = firstNonEmpty(me.Email, resp.Email)
	resp.DisplayName = firstNonEmpty(me.DisplayName, resp.DisplayName)

	if h.oidcClient != nil && strings.TrimSpace(claims.AccessToken) != "" {
		userInfo, refreshedClaims, err := h.fetchUserInfoWithRefresh(c.Request.Context(), claims)
		if err != nil {
			h.logger.Warn("failed to fetch zitadel userinfo for account profile",
				"request_id", c.GetString("request_id"),
				"error", err,
			)
		} else {
			applyUserInfoToResponse(&resp, userInfo)
			if h.sessionManager != nil && refreshedClaims.SessionID != "" {
				_, _ = h.sessionManager.UpdateProfile(
					c.Request.Context(),
					refreshedClaims.SessionID,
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
		}
	}

	resp.AvatarURL = accountAvatarURL(resp.IsAuthenticated, h.zitadelAssets)

	c.JSON(http.StatusOK, resp)
}

func (h *AccountHandler) fetchUserInfoWithRefresh(ctx context.Context, claims auth.Claims) (oidcclient.UserInfo, auth.Claims, error) {
	userInfo, err := h.oidcClient.FetchUserInfo(ctx, claims.AccessToken)
	if err == nil {
		return userInfo, claims, nil
	}
	if strings.TrimSpace(claims.RefreshToken) == "" || h.sessionManager == nil {
		return oidcclient.UserInfo{}, claims, err
	}

	tokens, refreshErr := h.oidcClient.Refresh(ctx, claims.RefreshToken)
	if refreshErr != nil {
		return oidcclient.UserInfo{}, claims, err
	}

	updated, updateErr := h.sessionManager.UpdateTokens(ctx, claims.SessionID, tokens.AccessToken, tokens.RefreshToken)
	if updateErr != nil {
		return oidcclient.UserInfo{}, claims, err
	}

	claims.AccessToken = updated.AccessToken
	claims.RefreshToken = updated.RefreshToken
	userInfo, err = h.oidcClient.FetchUserInfo(ctx, claims.AccessToken)
	return userInfo, claims, err
}

func accountMeFromClaims(claims auth.Claims) AccountMeResponse {
	return AccountMeResponse{
		IsAuthenticated: true,
		Username:        claims.Username,
		Email:           claims.Email,
		FirstName:       claims.FirstName,
		LastName:        claims.LastName,
		Nickname:        claims.Nickname,
		DisplayName:     claims.DisplayName,
		Gender:          claims.Gender,
		Language:        claims.Language,
		Scope:           claims.Scope,
	}
}

func applyUserInfoToResponse(resp *AccountMeResponse, userInfo oidcclient.UserInfo) {
	resp.Username = firstNonEmpty(userInfo.PreferredUsername, resp.Username)
	resp.Email = firstNonEmpty(userInfo.Email, resp.Email)
	resp.FirstName = firstNonEmpty(userInfo.GivenName, resp.FirstName)
	resp.LastName = firstNonEmpty(userInfo.FamilyName, resp.LastName)
	resp.Nickname = firstNonEmpty(userInfo.Nickname, resp.Nickname)
	resp.DisplayName = firstNonEmpty(userInfo.Name, resp.DisplayName, userInfo.PreferredUsername)
	resp.Gender = firstNonEmpty(userInfo.Gender, resp.Gender)
	resp.Language = firstNonEmpty(userInfo.Locale, resp.Language)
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

	if h.zitadelUser == nil || !h.zitadelUser.Enabled() {
		c.Error(httpcore.NewAPIError(http.StatusServiceUnavailable, "zitadel_not_configured", "profile updates require ZITADEL_SERVICE_USER_PAT"))
		return
	}

	updateReq := zitadeluser.UpdateProfileRequest{
		Username:    strings.TrimSpace(req.Username),
		FirstName:   strings.TrimSpace(req.FirstName),
		LastName:    strings.TrimSpace(req.LastName),
		Nickname:    strings.TrimSpace(req.Nickname),
		DisplayName: strings.TrimSpace(req.DisplayName),
		Gender:      strings.TrimSpace(req.Gender),
		Language:    strings.TrimSpace(req.Language),
	}

	if err := h.zitadelUser.UpdateHumanUser(c.Request.Context(), claims.Subject, updateReq); err != nil {
		h.logger.Warn("failed to update zitadel user profile",
			"request_id", c.GetString("request_id"),
			"user_id", claims.Subject,
			"error", err,
		)
		c.Error(httpcore.NewAPIError(http.StatusBadGateway, "zitadel_update_failed", "failed to update profile in Zitadel"))
		return
	}

	if h.sessionManager != nil {
		_, _ = h.sessionManager.UpdateProfile(
			c.Request.Context(),
			claims.SessionID,
			updateReq.Username,
			updateReq.FirstName,
			updateReq.LastName,
			updateReq.Nickname,
			updateReq.DisplayName,
			updateReq.Gender,
			updateReq.Language,
			claims.Email,
		)
		if updateReq.DisplayName != "" {
			displayName := updateReq.DisplayName
			_, _ = h.profileClient.UpdateMe(c.Request.Context(), claims, profile.UpdateMeRequest{DisplayName: &displayName})
		}
	}

	resp := AccountMeResponse{
		IsAuthenticated: true,
		UserID:          claims.Subject,
		Username:        firstNonEmpty(updateReq.Username, claims.Username),
		Email:           claims.Email,
		FirstName:       firstNonEmpty(updateReq.FirstName, claims.FirstName),
		LastName:        firstNonEmpty(updateReq.LastName, claims.LastName),
		Nickname:        firstNonEmpty(updateReq.Nickname, claims.Nickname),
		DisplayName:     firstNonEmpty(updateReq.DisplayName, claims.DisplayName),
		Gender:          firstNonEmpty(updateReq.Gender, claims.Gender),
		Language:        firstNonEmpty(updateReq.Language, claims.Language),
		Scope:           claims.Scope,
		AvatarURL:       accountAvatarURL(true, h.zitadelAssets),
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AccountHandler) GetAvatar(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "missing_claims", "missing auth claims"))
		return
	}
	if h.zitadelAssets == nil || !h.zitadelAssets.Enabled() {
		c.Error(httpcore.NewAPIError(http.StatusServiceUnavailable, "zitadel_not_configured", "avatar is not available"))
		return
	}

	accessToken, err := h.accessTokenForZitadelAssets(c.Request.Context(), claims)
	if err != nil {
		h.logger.Warn("failed to resolve access token for avatar",
			"request_id", c.GetString("request_id"),
			"error", err,
		)
		c.Error(httpcore.NewAPIError(http.StatusBadGateway, "avatar_fetch_failed", "failed to load profile photo"))
		return
	}

	avatar, err := h.zitadelAssets.GetMyAvatar(c.Request.Context(), accessToken)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			c.Error(httpcore.NewAPIError(http.StatusNotFound, "avatar_not_found", "profile photo not found"))
			return
		}
		if isZitadelAudienceError(err) {
			h.logger.Warn("zitadel avatar token missing audience scope",
				"request_id", c.GetString("request_id"),
				"error", err,
			)
			c.Error(httpcore.NewAPIError(
				http.StatusUnauthorized,
				"zitadel_audience_required",
				"Log out and log back in to enable profile photos",
			))
			return
		}
		h.logger.Warn("failed to fetch zitadel avatar",
			"request_id", c.GetString("request_id"),
			"error", err,
		)
		c.Error(httpcore.NewAPIError(http.StatusBadGateway, "avatar_fetch_failed", "failed to load profile photo"))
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
	if h.zitadelAssets == nil || !h.zitadelAssets.Enabled() {
		c.Error(httpcore.NewAPIError(http.StatusServiceUnavailable, "zitadel_not_configured", "avatar upload is not available"))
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

	accessToken, err := h.accessTokenForZitadelAssets(c.Request.Context(), claims)
	if err != nil {
		h.logger.Warn("failed to resolve access token for avatar upload",
			"request_id", c.GetString("request_id"),
			"error", err,
		)
		c.Error(httpcore.NewAPIError(http.StatusBadGateway, "avatar_upload_failed", "failed to upload profile photo"))
		return
	}

	filename := strings.TrimSpace(fileHeader.Filename)
	if filename == "" {
		filename = "avatar"
	}
	if err := h.zitadelAssets.UploadMyAvatar(c.Request.Context(), accessToken, filename, file); err != nil {
		if isZitadelAudienceError(err) {
			h.logger.Warn("zitadel avatar token missing audience scope",
				"request_id", c.GetString("request_id"),
				"user_id", claims.Subject,
				"error", err,
			)
			c.Error(httpcore.NewAPIError(
				http.StatusUnauthorized,
				"zitadel_audience_required",
				"Log out and log back in to enable profile photos",
			))
			return
		}
		h.logger.Warn("failed to upload zitadel avatar",
			"request_id", c.GetString("request_id"),
			"user_id", claims.Subject,
			"error", err,
		)
		c.Error(httpcore.NewAPIError(http.StatusBadGateway, "avatar_upload_failed", "failed to upload profile photo"))
		return
	}

	resp := AccountMeResponse{
		IsAuthenticated: true,
		UserID:          claims.Subject,
		Username:        firstNonEmpty(claims.Username, claims.Email),
		Email:           claims.Email,
		FirstName:       claims.FirstName,
		LastName:        claims.LastName,
		Nickname:        claims.Nickname,
		DisplayName:     claims.DisplayName,
		Gender:          claims.Gender,
		Language:        claims.Language,
		Scope:           claims.Scope,
		AvatarURL:       accountAvatarURL(true, h.zitadelAssets) + "?v=" + fmt.Sprint(time.Now().Unix()),
	}
	c.JSON(http.StatusOK, resp)
}

func (h *AccountHandler) accessTokenForZitadelAssets(ctx context.Context, claims auth.Claims) (string, error) {
	accessToken := strings.TrimSpace(claims.AccessToken)
	if accessToken == "" {
		return "", fmt.Errorf("missing access token")
	}
	if h.oidcClient == nil || h.sessionManager == nil || strings.TrimSpace(claims.RefreshToken) == "" {
		return accessToken, nil
	}

	tokens, err := h.oidcClient.Refresh(ctx, claims.RefreshToken)
	if err != nil {
		return accessToken, nil
	}
	updated, updateErr := h.sessionManager.UpdateTokens(ctx, claims.SessionID, tokens.AccessToken, tokens.RefreshToken)
	if updateErr != nil {
		return accessToken, nil
	}
	return strings.TrimSpace(updated.AccessToken), nil
}

func (h *AccountHandler) accessTokenWithRefresh(ctx context.Context, claims auth.Claims) (string, error) {
	accessToken := strings.TrimSpace(claims.AccessToken)
	if accessToken == "" {
		return "", fmt.Errorf("missing access token")
	}
	if h.oidcClient == nil || h.sessionManager == nil || strings.TrimSpace(claims.RefreshToken) == "" {
		return accessToken, nil
	}

	_, refreshedClaims, err := h.fetchUserInfoWithRefresh(ctx, claims)
	if err != nil {
		return accessToken, nil
	}
	return strings.TrimSpace(refreshedClaims.AccessToken), nil
}

func isZitadelAudienceError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "invalid audience") || strings.Contains(msg, "app-zxfako")
}

func accountAvatarURL(isAuthenticated bool, assetsClient *zitadelassets.Client) string {
	if !isAuthenticated || assetsClient == nil || !assetsClient.Enabled() {
		return ""
	}
	return "/api/v1/account/me/avatar"
}
