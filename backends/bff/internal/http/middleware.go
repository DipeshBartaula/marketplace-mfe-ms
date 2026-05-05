package http

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"github.com/gin-gonic/gin"
)

const requestIDHeader = "X-Request-ID"
const requestIDContextKey = "request_id"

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

func AuthMiddleware(verifier auth.TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawToken, err := auth.ExtractBearerToken(c.GetHeader("Authorization"))
		if err != nil {
			writeAPIError(c, apiError{
				StatusCode: http.StatusUnauthorized,
				Code:       "unauthorized",
				Message:    "missing or invalid bearer token",
			})
			return
		}

		claims, err := verifier.Verify(c.Request.Context(), rawToken)
		if err != nil {
			writeAPIError(c, apiError{
				StatusCode: http.StatusUnauthorized,
				Code:       "unauthorized",
				Message:    "token validation failed",
			})
			return
		}

		c.Request = c.Request.WithContext(auth.WithClaims(c.Request.Context(), claims))
		c.Next()
	}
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
