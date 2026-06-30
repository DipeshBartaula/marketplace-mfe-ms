package db

import (
	"context"
	"io"
	"log/slog"
	"testing"
)

func newTestDatabase(t *testing.T) *Database {
	t.Helper()

	database, err := NewDatabase(":memory:", slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("NewDatabase() failed: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})

	if err := database.InitSchema(); err != nil {
		t.Fatalf("InitSchema() failed: %v", err)
	}

	return database
}

func TestListConversationsReturnsEmptySlice(t *testing.T) {
	database := newTestDatabase(t)

	conversations, err := database.ListConversations(context.Background(), "user-without-conversations")
	if err != nil {
		t.Fatalf("ListConversations() failed: %v", err)
	}

	if conversations == nil {
		t.Fatal("expected empty slice, got nil")
	}
	if len(conversations) != 0 {
		t.Fatalf("expected no conversations, got %d", len(conversations))
	}
}

func TestGetConversationMessagesReturnsEmptySlice(t *testing.T) {
	database := newTestDatabase(t)

	if err := database.ensureUserExists(context.Background(), "buyer-1", "buyer-1"); err != nil {
		t.Fatalf("ensure buyer exists: %v", err)
	}
	if err := database.ensureUserExists(context.Background(), "seller-1", "seller-1"); err != nil {
		t.Fatalf("ensure seller exists: %v", err)
	}

	summary, err := database.CreateOrGetConversationWithSnapshot(context.Background(), "buyer-1", ConversationCreateInput{
		ListingID:         "listing-1",
		SellerID:          "seller-1",
		ListingTitle:      "Desk",
		ListingPrice:      42,
		ListingImageURL:   "",
		BuyerDisplayName:  "Buyer",
		SellerDisplayName: "Seller",
	})
	if err != nil {
		t.Fatalf("CreateOrGetConversationWithSnapshot() failed: %v", err)
	}

	messages, err := database.GetConversationMessages(context.Background(), summary.ID)
	if err != nil {
		t.Fatalf("GetConversationMessages() failed: %v", err)
	}

	if messages == nil {
		t.Fatal("expected empty slice, got nil")
	}
	if len(messages) != 0 {
		t.Fatalf("expected no messages, got %d", len(messages))
	}
}
