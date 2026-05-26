package http

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSetSessionCookies(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)

	SetSessionCookies(ctx, "sid-value", "csrf-value", false, 3600)

	cookies := rec.Header().Values("Set-Cookie")
	if len(cookies) != 2 {
		t.Fatalf("expected 2 cookies, got %d", len(cookies))
	}
	if !contains(cookies, "__Host-sid=sid-value") {
		t.Fatalf("missing session cookie: %v", cookies)
	}
	if !contains(cookies, "HttpOnly") {
		t.Fatalf("expected HttpOnly on session cookie: %v", cookies)
	}
	if !contains(cookies, "csrf=csrf-value") {
		t.Fatalf("missing csrf cookie: %v", cookies)
	}
}

func TestClearSessionCookies(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)

	ClearSessionCookies(ctx, false)
	cookies := rec.Header().Values("Set-Cookie")
	if !contains(cookies, "__Host-sid=") || !contains(cookies, "Max-Age=0") {
		t.Fatalf("expected cleared cookie, got %v", cookies)
	}
}

func contains(items []string, needle string) bool {
	for _, item := range items {
		if strings.Contains(item, needle) {
			return true
		}
	}
	return false
}
