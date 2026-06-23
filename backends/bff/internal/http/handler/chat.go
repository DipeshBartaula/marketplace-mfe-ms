package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/downstream"
	"github.com/gin-gonic/gin"
)

func NewChatProxy(targetBaseURL string, audience string, tokenProvider *downstream.TokenProvider) (gin.HandlerFunc, error) {
	target, err := url.Parse(targetBaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid chat target url: %w", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		// Call original director which sets up the target URL
		originalDirector(req)

		// Modify the request path from /api/v1/chat/* to /*
		// e.g., /api/v1/chat/api/conversations -> /api/conversations
		req.URL.Path = strings.TrimPrefix(req.URL.Path, "/api/v1/chat")
		if !strings.HasPrefix(req.URL.Path, "/") {
			req.URL.Path = "/" + req.URL.Path
		}

		// Keep the host matching the target
		req.Host = target.Host

		// Try to inject authentication token if claims are present
		claims, ok := auth.ClaimsFromContext(req.Context())
		if ok && tokenProvider != nil {
			token, err := tokenProvider.TokenForAudience(req.Context(), audience, claims)
			if err == nil && token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
		}
	}

	proxy.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Del("Access-Control-Allow-Origin")
		resp.Header.Del("Access-Control-Allow-Credentials")
		resp.Header.Del("Access-Control-Allow-Methods")
		resp.Header.Del("Access-Control-Allow-Headers")
		return nil
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		if err == context.Canceled {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`{"code":"bad_gateway","message":"failed to proxy request to chat service"}`))
	}

	return func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request)
	}, nil
}
