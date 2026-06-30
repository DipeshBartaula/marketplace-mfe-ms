package http

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"example.com/microfrontends-and-microservices/backends/profile-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/config"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/profile"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/zitadelassets"
)

type HealthHandler struct {
	cfg config.Config
}

func NewHealthHandler(cfg config.Config) *HealthHandler {
	return &HealthHandler{cfg: cfg}
}

func (h *HealthHandler) Healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *HealthHandler) Readyz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (h *HealthHandler) Version(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"version": h.cfg.Version})
}

type ProfileHandler struct {
	store         profile.Store
	zitadelAssets *zitadelassets.Client
	logger        *slog.Logger
}

func NewProfileHandler(store profile.Store, zitadelAssets *zitadelassets.Client, logger *slog.Logger) *ProfileHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &ProfileHandler{store: store, zitadelAssets: zitadelAssets, logger: logger}
}

func (h *ProfileHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeAPIError(w, r, apiError{StatusCode: http.StatusInternalServerError, Code: "missing_claims", Message: "missing auth claims"})
		return
	}

	me, err := h.store.GetMe(r.Context(), claims)
	if err != nil {
		writeProfileError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, me)
}

func (h *ProfileHandler) PatchMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeAPIError(w, r, apiError{StatusCode: http.StatusInternalServerError, Code: "missing_claims", Message: "missing auth claims"})
		return
	}

	var req profile.UpdateMeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAPIError(w, r, apiError{StatusCode: http.StatusBadRequest, Code: "invalid_request", Message: "invalid JSON request body"})
		return
	}

	me, err := h.store.UpdateMe(r.Context(), claims, req)
	if err != nil {
		writeProfileError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, me)
}

func (h *ProfileHandler) GetAvatar(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeAPIError(w, r, apiError{StatusCode: http.StatusInternalServerError, Code: "missing_claims", Message: "missing auth claims"})
		return
	}
	if h.zitadelAssets == nil || !h.zitadelAssets.Enabled() {
		writeAPIError(w, r, apiError{StatusCode: http.StatusServiceUnavailable, Code: "zitadel_not_configured", Message: "avatar is not available"})
		return
	}

	accessToken := strings.TrimSpace(claims.AccessToken)
	if accessToken == "" {
		writeAPIError(w, r, apiError{StatusCode: http.StatusBadRequest, Code: "missing_access_token", Message: "access token is required for avatar"})
		return
	}

	avatar, err := h.zitadelAssets.GetMyAvatar(r.Context(), accessToken)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			writeAPIError(w, r, apiError{StatusCode: http.StatusNotFound, Code: "avatar_not_found", Message: "profile photo not found"})
			return
		}
		if isZitadelAudienceError(err) {
			writeAPIError(w, r, apiError{
				StatusCode: http.StatusUnauthorized,
				Code:       "zitadel_audience_required",
				Message:    "Log out and log back in to enable profile photos",
			})
			return
		}
		h.logger.Warn("failed to fetch zitadel avatar", "request_id", requestIDFromContext(r.Context()), "error", err)
		writeAPIError(w, r, apiError{StatusCode: http.StatusBadGateway, Code: "avatar_fetch_failed", Message: "failed to load profile photo"})
		return
	}
	defer avatar.Body.Close()

	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("Content-Type", avatar.ContentType)
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, avatar.Body)
}

func (h *ProfileHandler) PutAvatar(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeAPIError(w, r, apiError{StatusCode: http.StatusInternalServerError, Code: "missing_claims", Message: "missing auth claims"})
		return
	}
	if h.zitadelAssets == nil || !h.zitadelAssets.Enabled() {
		writeAPIError(w, r, apiError{StatusCode: http.StatusServiceUnavailable, Code: "zitadel_not_configured", Message: "avatar upload is not available"})
		return
	}

	if err := r.ParseMultipartForm(2 << 20); err != nil {
		writeAPIError(w, r, apiError{StatusCode: http.StatusBadRequest, Code: "invalid_request", Message: "failed to parse multipart form"})
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeAPIError(w, r, apiError{StatusCode: http.StatusBadRequest, Code: "invalid_request", Message: "file is required"})
		return
	}
	defer file.Close()

	accessToken := strings.TrimSpace(claims.AccessToken)
	if accessToken == "" {
		writeAPIError(w, r, apiError{StatusCode: http.StatusBadRequest, Code: "missing_access_token", Message: "access token is required for avatar upload"})
		return
	}

	filename := strings.TrimSpace(header.Filename)
	if filename == "" {
		filename = "avatar"
	}
	if header.Size > zitadelassets.MaxAvatarBytes {
		writeAPIError(w, r, apiError{
			StatusCode: http.StatusBadRequest,
			Code:       "avatar_too_large",
			Message:    zitadelassets.AvatarTooLargeMessage(),
		})
		return
	}
	if err := h.zitadelAssets.UploadMyAvatar(r.Context(), accessToken, filename, file); err != nil {
		if zitadelassets.IsFileTooLargeError(err) {
			writeAPIError(w, r, apiError{
				StatusCode: http.StatusBadRequest,
				Code:       "avatar_too_large",
				Message:    zitadelassets.AvatarTooLargeMessage(),
			})
			return
		}
		if isZitadelAudienceError(err) {
			writeAPIError(w, r, apiError{
				StatusCode: http.StatusUnauthorized,
				Code:       "zitadel_audience_required",
				Message:    "Log out and log back in to enable profile photos",
			})
			return
		}
		h.logger.Warn("failed to upload zitadel avatar", "request_id", requestIDFromContext(r.Context()), "error", err)
		writeAPIError(w, r, apiError{StatusCode: http.StatusBadGateway, Code: "avatar_upload_failed", Message: "failed to upload profile photo"})
		return
	}

	me, err := h.store.GetMe(r.Context(), claims)
	if err != nil {
		writeProfileError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, me)
}

func writeProfileError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, profile.ErrUserIDRequired):
		writeAPIError(w, r, apiError{StatusCode: http.StatusBadRequest, Code: "invalid_request", Message: err.Error()})
	case errors.Is(err, profile.ErrMissingAccessToken):
		writeAPIError(w, r, apiError{
			StatusCode: http.StatusUnauthorized,
			Code:       "missing_access_token",
			Message:    "Log out and log back in to update your profile",
		})
	case errors.Is(err, profile.ErrZitadelNotConfigured):
		writeAPIError(w, r, apiError{StatusCode: http.StatusServiceUnavailable, Code: "zitadel_not_configured", Message: "profile service is not configured for Zitadel"})
	default:
		if strings.Contains(strings.ToLower(err.Error()), "invalid audience") || strings.Contains(strings.ToLower(err.Error()), "app-zxfako") {
			writeAPIError(w, r, apiError{
				StatusCode: http.StatusUnauthorized,
				Code:       "zitadel_audience_required",
				Message:    "Log out and log back in to enable profile updates",
			})
			return
		}
		if strings.Contains(strings.ToLower(err.Error()), "get user") {
			writeAPIError(w, r, apiError{StatusCode: http.StatusBadGateway, Code: "zitadel_profile_failed", Message: "failed to load profile from Zitadel"})
			return
		}
		if strings.Contains(strings.ToLower(err.Error()), "zitadel") {
			writeAPIError(w, r, apiError{StatusCode: http.StatusBadGateway, Code: "zitadel_update_failed", Message: "failed to update profile in Zitadel"})
			return
		}
		writeAPIError(w, r, defaultInternalError())
	}
}

func isZitadelAudienceError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "invalid audience") || strings.Contains(msg, "app-zxfako")
}
