package http

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/session"
	"github.com/gin-gonic/gin"
)

const requestIDHeader = "X-Request-ID"
const requestIDContextKey = "request_id"
const sessionCookieName = "__Host-sid"
const csrfCookieName = "csrf"
const csrfHeaderName = "X-CSRF-Token"

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader(requestIDHeader)
		if requestID == "" {
			requestID = newRequestID()
		}
		c.Set(requestIDContextKey, requestID)
		c.Writer.Header().Set(requestIDHeader, requestID)
		c.Next()
	}
}

func CORSMiddleware(allowedOrigins []string) gin.HandlerFunc {
	allowSet := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		trimmed := strings.TrimSpace(origin)
		if trimmed == "" {
			continue
		}
		allowSet[trimmed] = struct{}{}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			if _, ok := allowSet[origin]; ok {
				c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
				c.Writer.Header().Set("Vary", "Origin")
				c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
				c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token, X-Request-ID")
				c.Writer.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
			}
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func LoggingMiddleware(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		logger.Info("request completed",
			"request_id", requestIDFromContext(c),
			"method", method,
			"path", path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
		)
	}
}

func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		writeAPIError(c, apiError{
			StatusCode: http.StatusInternalServerError,
			Code:       "panic_recovered",
			Message:    fmt.Sprintf("panic recovered: %v", recovered),
		})
	})
}

func ErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}
		writeAPIError(c, classifyError(c.Errors.Last().Err))
	}
}

func SessionAuthMiddleware(manager *session.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		sid, err := c.Cookie(sessionCookieName)
		if err != nil || strings.TrimSpace(sid) == "" {
			writeAPIError(c, apiError{StatusCode: http.StatusUnauthorized, Code: "unauthorized", Message: "missing session"})
			return
		}

		record, err := manager.Get(c.Request.Context(), sid)
		if err != nil {
			writeAPIError(c, apiError{StatusCode: http.StatusUnauthorized, Code: "unauthorized", Message: "invalid or expired session"})
			return
		}

		claims := auth.Claims{
			Subject:      record.Subject,
			Email:        record.Email,
			DisplayName:  record.DisplayName,
			Username:     record.Username,
			FirstName:    record.FirstName,
			LastName:     record.LastName,
			Nickname:     record.Nickname,
			Gender:       record.Gender,
			Language:     record.Language,
			Scope:        record.Scope,
			AccessToken:  record.AccessToken,
			RefreshToken: record.RefreshToken,
			IDToken:      record.IDToken,
			SessionID:    record.ID,
			CSRFToken:    record.CSRFToken,
		}
		c.Request = c.Request.WithContext(auth.WithClaims(c.Request.Context(), claims))
		c.Next()
	}
}

func CSRFMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		default:
			c.Next()
			return
		}

		claims, ok := auth.ClaimsFromContext(c.Request.Context())
		if !ok {
			writeAPIError(c, apiError{StatusCode: http.StatusUnauthorized, Code: "unauthorized", Message: "missing auth context"})
			return
		}

		cookieToken, err := c.Cookie(csrfCookieName)
		if err != nil || cookieToken == "" {
			writeAPIError(c, apiError{StatusCode: http.StatusForbidden, Code: "csrf_failed", Message: "missing csrf cookie"})
			return
		}
		headerToken := strings.TrimSpace(c.GetHeader(csrfHeaderName))
		if headerToken == "" || headerToken != cookieToken || headerToken != claims.CSRFToken {
			writeAPIError(c, apiError{StatusCode: http.StatusForbidden, Code: "csrf_failed", Message: "csrf validation failed"})
			return
		}
		c.Next()
	}
}

func SetSessionCookies(c *gin.Context, sessionID string, csrfToken string, secure bool, maxAgeSeconds int) {
	sameSite := http.SameSiteLaxMode
	c.SetSameSite(sameSite)
	c.SetCookie(sessionCookieName, sessionID, maxAgeSeconds, "/", "", secure, true)
	c.SetCookie(csrfCookieName, csrfToken, maxAgeSeconds, "/", "", secure, false)
}

func ClearSessionCookies(c *gin.Context, secure bool) {
	sameSite := http.SameSiteLaxMode
	c.SetSameSite(sameSite)
	c.SetCookie(sessionCookieName, "", -1, "/", "", secure, true)
	c.SetCookie(csrfCookieName, "", -1, "/", "", secure, false)
}

func requestIDFromContext(c *gin.Context) string {
	requestID, exists := c.Get(requestIDContextKey)
	if !exists {
		return ""
	}
	if value, ok := requestID.(string); ok {
		return value
	}
	return ""
}

func newRequestID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("fallback-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
