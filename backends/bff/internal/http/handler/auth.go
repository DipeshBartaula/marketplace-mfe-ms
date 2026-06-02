package handler

import (
	"net/http"
	"strings"
	"time"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"example.com/microfrontends-and-microservices/backends/bff/internal/oidcclient"
	"example.com/microfrontends-and-microservices/backends/bff/internal/session"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthHandler struct {
	oidcClient         *oidcclient.Client
	sessionManager     *session.Manager
	stateSecret        []byte
	defaultReturnTo    string
	cookieSecure       bool
	sessionAbsoluteTTL time.Duration
}

func NewAuthHandler(
	oidcClient *oidcclient.Client,
	sessionManager *session.Manager,
	stateSecret string,
	defaultReturnTo string,
	cookieSecure bool,
	sessionAbsoluteTTL time.Duration,
) *AuthHandler {
	return &AuthHandler{
		oidcClient:         oidcClient,
		sessionManager:     sessionManager,
		stateSecret:        []byte(stateSecret),
		defaultReturnTo:    defaultReturnTo,
		cookieSecure:       cookieSecure,
		sessionAbsoluteTTL: sessionAbsoluteTTL,
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	returnTo := strings.TrimSpace(c.Query("returnTo"))
	if returnTo == "" {
		returnTo = h.defaultReturnTo
	}
	state, err := h.signState(returnTo)
	if err != nil {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "state_sign_error", "failed to initialize auth flow"))
		return
	}
	if err := h.oidcClient.BeginAuthorization(c.Writer, c.Request, state); err != nil {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "auth_redirect_failed", "failed to initialize auth redirect"))
		return
	}
}

func (h *AuthHandler) Callback(c *gin.Context) {
	code := strings.TrimSpace(c.Query("code"))
	if code == "" {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_callback", "missing code"))
		return
	}

	state, err := h.oidcClient.ReadState(c.Writer, c.Request)
	if err != nil {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_state", "invalid login state"))
		return
	}

	returnTo, err := h.verifyState(state)
	if err != nil {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_state", "invalid login state"))
		return
	}

	tokens, err := h.oidcClient.ExchangeCodeWithPKCE(c.Request.Context(), c.Writer, c.Request, code)
	if err != nil {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "token_exchange_failed", "failed to exchange authorization code"))
		return
	}
	identity, err := h.oidcClient.ParseIdentity(tokens)
	if err != nil {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "invalid_identity", "failed to parse identity"))
		return
	}

	record, err := h.sessionManager.Create(c.Request.Context(), identity.Subject, identity.Email, identity.Scope, tokens.AccessToken, tokens.RefreshToken, tokens.IDToken)
	if err != nil {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "session_create_failed", "failed to create session"))
		return
	}

	httpcore.SetSessionCookies(c, record.ID, record.CSRFToken, h.cookieSecure, int(h.sessionAbsoluteTTL.Seconds()))
	c.Redirect(http.StatusFound, returnTo)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusUnauthorized, "unauthorized", "missing auth context"))
		return
	}

	if err := h.sessionManager.Delete(c.Request.Context(), claims.SessionID); err != nil {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "logout_failed", "failed to remove session"))
		return
	}
	httpcore.ClearSessionCookies(c, h.cookieSecure)

	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"logoutUrl": h.oidcClient.RPLogoutURL(claims.IDToken),
	})
}

func (h *AuthHandler) signState(returnTo string) (string, error) {
	now := time.Now().UTC()
	claims := jwt.MapClaims{
		"returnTo": returnTo,
		"exp":      now.Add(10 * time.Minute).Unix(),
		"iat":      now.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(h.stateSecret)
}

func (h *AuthHandler) verifyState(raw string) (string, error) {
	token, err := jwt.Parse(raw, func(token *jwt.Token) (any, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return h.stateSecret, nil
	})
	if err != nil || !token.Valid {
		return "", jwt.ErrTokenMalformed
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", jwt.ErrTokenMalformed
	}
	returnTo, _ := claims["returnTo"].(string)
	if strings.TrimSpace(returnTo) == "" {
		returnTo = h.defaultReturnTo
	}
	return returnTo, nil
}
