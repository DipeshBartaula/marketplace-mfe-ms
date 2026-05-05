package http

import (
	"encoding/json"
	"net/http"

	"example.com/microfrontends-and-microservices/backends/profile-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/config"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/profile"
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
	store profile.Store
}

func NewProfileHandler(store profile.Store) *ProfileHandler {
	return &ProfileHandler{store: store}
}

func (h *ProfileHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeAPIError(w, r, apiError{StatusCode: http.StatusInternalServerError, Code: "missing_claims", Message: "missing auth claims"})
		return
	}

	me, err := h.store.GetMe(r.Context(), claims.Subject, claims.Email)
	if err != nil {
		writeAPIError(w, r, defaultInternalError())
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

	me, err := h.store.UpdateMe(r.Context(), claims.Subject, claims.Email, req)
	if err != nil {
		writeAPIError(w, r, defaultInternalError())
		return
	}
	writeJSON(w, http.StatusOK, me)
}
