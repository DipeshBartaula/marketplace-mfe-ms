package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	userapp "user-service/internal/user/application"
	"user-service/internal/user/domain"
	"user-service/internal/user/infrastructure/auth"
)

type Deps struct {
	Verifier     *auth.OIDCVerifier
	App          *userapp.Service
	AdminScope   string
	ServiceName  string
	ServiceVer   string
	MaxBodyBytes int64
}

func NewServer(d Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"service": d.ServiceName,
			"ts":      time.Now().UTC().Format(time.RFC3339Nano),
		})
	})

	authMw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, err := bearerToken(r.Header.Get("Authorization"))
			if err != nil {
				writeError(w, http.StatusUnauthorized, "missing_or_invalid_token")
				return
			}
			vt, err := d.Verifier.VerifyAccessToken(r.Context(), raw)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "invalid_token")
				return
			}
			ctx := context.WithValue(r.Context(), ctxKeyVerifiedToken{}, vt)
			ctx = context.WithValue(ctx, ctxKeyRawToken{}, raw)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}

	mux.Handle("/v1/me", authMw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed")
			return
		}
		u, err := d.App.GetMe(r.Context(), rawTokenFrom(r.Context()))
		if err != nil {
			writeError(w, http.StatusBadGateway, "zitadel_error")
			return
		}
		writeJSON(w, http.StatusOK, userDTOFromDomain(u))
	})))

	mux.Handle("/v1/users/", authMw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed")
			return
		}

		vt := verifiedTokenFrom(r.Context())
		if d.AdminScope != "" && (vt == nil || !vt.Claims.HasScope(d.AdminScope)) {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		userID := strings.TrimPrefix(r.URL.Path, "/v1/users/")
		userID = strings.Trim(userID, "/")
		if userID == "" || strings.Contains(userID, "/") {
			writeError(w, http.StatusBadRequest, "invalid_user_id")
			return
		}

		u, err := d.App.GetUserByIDAdmin(r.Context(), userID)
		if err != nil {
			if errors.Is(err, userapp.ErrAdminNotConfigured) {
				writeError(w, http.StatusInternalServerError, "admin_not_configured")
				return
			}
			writeError(w, http.StatusBadGateway, "zitadel_error")
			return
		}
		writeJSON(w, http.StatusOK, userDTOFromDomain(u))
	})))

	return withJSONContentType(mux)
}

type ctxKeyVerifiedToken struct{}
type ctxKeyRawToken struct{}

func verifiedTokenFrom(ctx context.Context) *auth.VerifiedToken {
	vt, _ := ctx.Value(ctxKeyVerifiedToken{}).(*auth.VerifiedToken)
	return vt
}

func rawTokenFrom(ctx context.Context) string {
	raw, _ := ctx.Value(ctxKeyRawToken{}).(string)
	return raw
}

func bearerToken(headerVal string) (string, error) {
	const prefix = "Bearer "
	if !strings.HasPrefix(headerVal, prefix) {
		return "", errors.New("not bearer")
	}
	token := strings.TrimSpace(strings.TrimPrefix(headerVal, prefix))
	if token == "" {
		return "", errors.New("empty token")
	}
	return token, nil
}

func withJSONContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]any{"error": code})
}

type userDTO struct {
	ID                  string `json:"id"`
	PreferredUsername   string `json:"preferredUsername,omitempty"`
	Name                string `json:"name,omitempty"`
	GivenName           string `json:"givenName,omitempty"`
	FamilyName          string `json:"familyName,omitempty"`
	Nickname            string `json:"nickname,omitempty"`
	Email               string `json:"email,omitempty"`
	EmailVerified       bool   `json:"emailVerified,omitempty"`
	PhoneNumber         string `json:"phoneNumber,omitempty"`
	PhoneNumberVerified bool   `json:"phoneNumberVerified,omitempty"`
	AvatarURL           string `json:"avatarUrl,omitempty"`
	UpdatedAt           string `json:"updatedAt,omitempty"`
}

func userDTOFromDomain(u domain.User) userDTO {
	dto := userDTO{
		ID:                  u.ID,
		PreferredUsername:   u.PreferredUsername,
		Name:                u.Name,
		GivenName:           u.GivenName,
		FamilyName:          u.FamilyName,
		Nickname:            u.Nickname,
		Email:               u.Email,
		EmailVerified:       u.EmailVerified,
		PhoneNumber:         u.PhoneNumber,
		PhoneNumberVerified: u.PhoneNumberVerified,
		AvatarURL:           u.AvatarURL,
	}
	if !u.UpdatedAt.IsZero() {
		dto.UpdatedAt = u.UpdatedAt.UTC().Format(time.RFC3339Nano)
	}
	return dto
}
