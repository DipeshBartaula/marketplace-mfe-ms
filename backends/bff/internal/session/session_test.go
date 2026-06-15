package session

import (
	"context"
	"testing"
	"time"
)

func TestManagerCreateAndGet(t *testing.T) {
	store := NewMemoryStore()
	manager := NewManager(store, 30*time.Minute, 24*time.Hour)
	fixedNow := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	manager.now = func() time.Time { return fixedNow }

	record, err := manager.Create(context.Background(), "user-1", "user@example.com", "User One", "First", "Last", "Nick", "male", "en", "openid", "a", "r", "i")
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	if record.ID == "" || record.CSRFToken == "" {
		t.Fatal("expected generated session and csrf tokens")
	}

	manager.now = func() time.Time { return fixedNow.Add(10 * time.Minute) }
	loaded, err := manager.Get(context.Background(), record.ID)
	if err != nil {
		t.Fatalf("Get() err = %v", err)
	}
	if loaded.Subject != "user-1" {
		t.Fatalf("expected subject user-1, got %s", loaded.Subject)
	}
}

func TestManagerExpiresByIdleTTL(t *testing.T) {
	store := NewMemoryStore()
	manager := NewManager(store, 30*time.Minute, 24*time.Hour)
	fixedNow := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	manager.now = func() time.Time { return fixedNow }

	record, err := manager.Create(context.Background(), "user-1", "user@example.com", "User One", "First", "Last", "Nick", "male", "en", "openid", "a", "r", "i")
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	manager.now = func() time.Time { return fixedNow.Add(31 * time.Minute) }
	_, err = manager.Get(context.Background(), record.ID)
	if err == nil {
		t.Fatal("expected idle expiration")
	}
}

func TestManagerDelete(t *testing.T) {
	store := NewMemoryStore()
	manager := NewManager(store, 30*time.Minute, 24*time.Hour)
	record, err := manager.Create(context.Background(), "user-1", "user@example.com", "User One", "First", "Last", "Nick", "male", "en", "openid", "a", "r", "i")
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	if err := manager.Delete(context.Background(), record.ID); err != nil {
		t.Fatalf("Delete() err = %v", err)
	}
	_, err = manager.Get(context.Background(), record.ID)
	if err == nil {
		t.Fatal("expected not found after delete")
	}
}

func TestManagerUpdateTokens(t *testing.T) {
	store := NewMemoryStore()
	manager := NewManager(store, 30*time.Minute, 24*time.Hour)
	record, err := manager.Create(context.Background(), "user-1", "user@example.com", "User One", "First", "Last", "Nick", "male", "en", "openid", "a", "r", "i")
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}

	updated, err := manager.UpdateTokens(context.Background(), record.ID, "new-access", "new-refresh")
	if err != nil {
		t.Fatalf("UpdateTokens() err = %v", err)
	}
	if updated.AccessToken != "new-access" || updated.RefreshToken != "new-refresh" {
		t.Fatalf("expected updated tokens, got access=%s refresh=%s", updated.AccessToken, updated.RefreshToken)
	}
}
