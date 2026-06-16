package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type Listing struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	SellerID string `json:"seller_id"`
}

type Conversation struct {
	ID        string `json:"id"`
	ListingID string `json:"listing_id"`
	BuyerID   string `json:"buyer_id"`
	SellerID  string `json:"seller_id"`
}

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	SenderID       string    `json:"sender_id"`
	MessageText    string    `json:"message_text"`
	CreatedAt      time.Time `json:"created_at"`
}

type Database struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewDatabase(dbPath string, logger *slog.Logger) (*Database, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA foreign_keys=ON;",
	}
	for _, pragma := range pragmas {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("failed to execute pragma (%s): %w", pragma, err)
		}
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	logger.Info("sqlite database initialized", "path", dbPath, "journal_mode", "WAL", "foreign_keys", "ON")

	return &Database{
		db:     db,
		logger: logger,
	}, nil
}

func (d *Database) Close() error {
	return d.db.Close()
}

func (d *Database) InitSchema() error {
	schemaQueries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			username TEXT UNIQUE
		);`,
		`CREATE TABLE IF NOT EXISTS listings (
			id TEXT PRIMARY KEY,
			title TEXT,
			seller_id TEXT,
			FOREIGN KEY(seller_id) REFERENCES users(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS conversations (
			id TEXT PRIMARY KEY,
			listing_id TEXT,
			buyer_id TEXT,
			seller_id TEXT,
			FOREIGN KEY(listing_id) REFERENCES listings(id) ON DELETE CASCADE,
			FOREIGN KEY(buyer_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY(seller_id) REFERENCES users(id) ON DELETE CASCADE,
			UNIQUE(listing_id, buyer_id)
		);`,
		`CREATE TABLE IF NOT EXISTS messages (
			id TEXT PRIMARY KEY,
			conversation_id TEXT,
			sender_id TEXT,
			message_text TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(conversation_id) REFERENCES conversations(id) ON DELETE CASCADE,
			FOREIGN KEY(sender_id) REFERENCES users(id) ON DELETE CASCADE
		);`,
	}

	for _, query := range schemaQueries {
		if _, err := d.db.Exec(query); err != nil {
			return fmt.Errorf("failed to execute schema query: %w", err)
		}
	}

	d.logger.Info("database schema tables verified/created successfully")
	return nil
}

func (d *Database) SeedMockData() error {
	mockUsers := []User{
		{ID: "user-buyer-1", Username: "john_buyer"},
		{ID: "user-buyer-2", Username: "alice_buyer"},
		{ID: "user-seller-1", Username: "bob_seller"},
	}

	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, u := range mockUsers {
		_, err := tx.Exec(`
			INSERT OR IGNORE INTO users (id, username)
			VALUES (?, ?)`, u.ID, u.Username)
		if err != nil {
			return fmt.Errorf("failed to seed user %s: %w", u.Username, err)
		}
	}

	mockListings := []Listing{
		{ID: "listing-bike-123", Title: "Vintage Retro Bicycle", SellerID: "user-seller-1"},
		{ID: "listing-mac-456", Title: "MacBook Pro M1 2021", SellerID: "user-seller-1"},
	}

	for _, l := range mockListings {
		_, err := tx.Exec(`
			INSERT OR IGNORE INTO listings (id, title, seller_id)
			VALUES (?, ?, ?)`, l.ID, l.Title, l.SellerID)
		if err != nil {
			return fmt.Errorf("failed to seed listing %s: %w", l.Title, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit mock seed transaction: %w", err)
	}

	d.logger.Info("database mock data seeded successfully")
	return nil
}

func (d *Database) GetListing(ctx context.Context, id string) (Listing, error) {
	var l Listing
	query := `SELECT id, title, seller_id FROM listings WHERE id = ?`
	err := d.db.QueryRowContext(ctx, query, id).Scan(&l.ID, &l.Title, &l.SellerID)
	if errors.Is(err, sql.ErrNoRows) {
		return Listing{}, fmt.Errorf("listing not found: %s", id)
	}
	return l, err
}

func (d *Database) GetConversation(ctx context.Context, id string) (Conversation, error) {
	var c Conversation
	query := `SELECT id, listing_id, buyer_id, seller_id FROM conversations WHERE id = ?`
	err := d.db.QueryRowContext(ctx, query, id).Scan(&c.ID, &c.ListingID, &c.BuyerID, &c.SellerID)
	if errors.Is(err, sql.ErrNoRows) {
		return Conversation{}, fmt.Errorf("conversation not found: %s", id)
	}
	return c, err
}

func (d *Database) CreateOrGetConversation(ctx context.Context, listingID, buyerID, sellerID string) (Conversation, error) {
	newID := uuid.New().String()
	
	query := `
		INSERT INTO conversations (id, listing_id, buyer_id, seller_id)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(listing_id, buyer_id) DO UPDATE SET listing_id=listing_id
		RETURNING id, listing_id, buyer_id, seller_id
	`
	
	var c Conversation
	err := d.db.QueryRowContext(ctx, query, newID, listingID, buyerID, sellerID).Scan(
		&c.ID, &c.ListingID, &c.BuyerID, &c.SellerID,
	)
	if err != nil {
		return Conversation{}, fmt.Errorf("upsert conversation query failed: %w", err)
	}
	
	return c, nil
}

func (d *Database) GetUserConversations(ctx context.Context, userID string) ([]Conversation, error) {
	query := `
		SELECT id, listing_id, buyer_id, seller_id 
		FROM conversations 
		WHERE buyer_id = ? OR seller_id = ?
		ORDER BY id DESC
	`
	rows, err := d.db.QueryContext(ctx, query, userID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query user conversations: %w", err)
	}
	defer rows.Close()

	var conversations []Conversation
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(&c.ID, &c.ListingID, &c.BuyerID, &c.SellerID); err != nil {
			return nil, fmt.Errorf("failed to scan conversation row: %w", err)
		}
		conversations = append(conversations, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error reading conversation rows: %w", err)
	}

	return conversations, nil
}

func (d *Database) GetConversationMessages(ctx context.Context, conversationID string) ([]Message, error) {
	query := `
		SELECT id, conversation_id, sender_id, message_text, created_at
		FROM messages
		WHERE conversation_id = ?
		ORDER BY created_at ASC
	`
	rows, err := d.db.QueryContext(ctx, query, conversationID)
	if err != nil {
		return nil, fmt.Errorf("failed to query messages: %w", err)
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		var createdAtStr string
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.MessageText, &createdAtStr); err != nil {
			return nil, fmt.Errorf("failed to scan message row: %w", err)
		}
		
		t, err := time.Parse("2006-01-02 15:04:05", createdAtStr)
		if err != nil {
			t, err = time.Parse(time.RFC3339, createdAtStr)
			if err != nil {
				t = time.Now()
			}
		}
		m.CreatedAt = t
		messages = append(messages, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error reading message rows: %w", err)
	}

	return messages, nil
}

func (d *Database) CreateMessage(ctx context.Context, conversationID, senderID, text string) (Message, error) {
	id := uuid.New().String()
	
	insertQuery := `
		INSERT INTO messages (id, conversation_id, sender_id, message_text)
		VALUES (?, ?, ?, ?)
	`
	_, err := d.db.ExecContext(ctx, insertQuery, id, conversationID, senderID, text)
	if err != nil {
		return Message{}, fmt.Errorf("failed to insert message: %w", err)
	}

	selectQuery := `
		SELECT id, conversation_id, sender_id, message_text, created_at
		FROM messages
		WHERE id = ?
	`
	var m Message
	var createdAtStr string
	err = d.db.QueryRowContext(ctx, selectQuery, id).Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.MessageText, &createdAtStr)
	if err != nil {
		return Message{}, fmt.Errorf("failed to fetch inserted message: %w", err)
	}

	t, err := time.Parse("2006-01-02 15:04:05", createdAtStr)
	if err != nil {
		t, err = time.Parse(time.RFC3339, createdAtStr)
		if err != nil {
			t = time.Now()
		}
	}
	m.CreatedAt = t

	return m, nil
}
