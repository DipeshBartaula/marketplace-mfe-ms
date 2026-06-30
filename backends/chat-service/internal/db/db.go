package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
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
	ID                string     `json:"id"`
	ListingID         string     `json:"listing_id"`
	BuyerID           string     `json:"buyer_id"`
	SellerID          string     `json:"seller_id"`
	ListingTitle      string     `json:"listing_title"`
	ListingPrice      float64    `json:"listing_price"`
	ListingImageURL   string     `json:"listing_image_url"`
	BuyerDisplayName  string     `json:"buyer_display_name"`
	SellerDisplayName string     `json:"seller_display_name"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	BuyerLastReadAt   *time.Time `json:"buyer_last_read_at,omitempty"`
	SellerLastReadAt  *time.Time `json:"seller_last_read_at,omitempty"`
}

type ConversationCreateInput struct {
	ListingID         string  `json:"listing_id"`
	SellerID          string  `json:"seller_id"`
	ListingTitle      string  `json:"listing_title"`
	ListingPrice      float64 `json:"listing_price"`
	ListingImageURL   string  `json:"listing_image_url"`
	BuyerDisplayName  string  `json:"buyer_display_name"`
	SellerDisplayName string  `json:"seller_display_name"`
}

type ConversationSummary struct {
	ID                     string    `json:"id"`
	ListingID              string    `json:"listingId"`
	BuyerID                string    `json:"buyerId"`
	SellerID               string    `json:"sellerId"`
	ListingTitle           string    `json:"listingTitle"`
	ListingPrice           float64   `json:"listingPrice"`
	ListingImageURL        string    `json:"listingImageUrl"`
	CounterpartDisplayName string    `json:"counterpartDisplayName"`
	LastMessageText        string    `json:"lastMessageText"`
	LastMessageAt          time.Time `json:"lastMessageAt"`
	LastMessageSenderID    string    `json:"lastMessageSenderId"`
	UnreadCount            int       `json:"unreadCount"`
}

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderID       string    `json:"senderId"`
	MessageText    string    `json:"text"`
	CreatedAt      time.Time `json:"createdAt"`
}

type MessageQuery struct {
	Limit  int
	Before string
}

type StreamEvent struct {
	Type             string              `json:"type"`
	Conversation     ConversationSummary `json:"conversation"`
	Message          *Message            `json:"message,omitempty"`
	TotalUnreadCount int                 `json:"totalUnreadCount"`
}

type Database struct {
	db     *sql.DB
	logger *slog.Logger
}

const timeLayout = time.RFC3339Nano

func NewDatabase(dbPath string, logger *slog.Logger) (*Database, error) {
	if dbPath == ":memory:" {
		dbPath = "file::memory:?cache=shared"
	}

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

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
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
			listing_id TEXT NOT NULL,
			buyer_id TEXT NOT NULL,
			seller_id TEXT NOT NULL,
			listing_title TEXT NOT NULL DEFAULT '',
			listing_price REAL NOT NULL DEFAULT 0,
			listing_image_url TEXT NOT NULL DEFAULT '',
			buyer_display_name TEXT NOT NULL DEFAULT '',
			seller_display_name TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			buyer_last_read_at TEXT,
			seller_last_read_at TEXT,
			FOREIGN KEY(buyer_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY(seller_id) REFERENCES users(id) ON DELETE CASCADE,
			UNIQUE(listing_id, buyer_id)
		);`,
		`CREATE TABLE IF NOT EXISTS messages (
			id TEXT PRIMARY KEY,
			conversation_id TEXT NOT NULL,
			sender_id TEXT NOT NULL,
			message_text TEXT NOT NULL,
			created_at TEXT NOT NULL,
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
	var createdAt string
	var updatedAt string
	var buyerLastRead sql.NullString
	var sellerLastRead sql.NullString

	query := `
		SELECT id, listing_id, buyer_id, seller_id, listing_title, listing_price, listing_image_url,
			buyer_display_name, seller_display_name, created_at, updated_at, buyer_last_read_at, seller_last_read_at
		FROM conversations
		WHERE id = ?
	`
	err := d.db.QueryRowContext(ctx, query, id).Scan(
		&c.ID,
		&c.ListingID,
		&c.BuyerID,
		&c.SellerID,
		&c.ListingTitle,
		&c.ListingPrice,
		&c.ListingImageURL,
		&c.BuyerDisplayName,
		&c.SellerDisplayName,
		&createdAt,
		&updatedAt,
		&buyerLastRead,
		&sellerLastRead,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Conversation{}, fmt.Errorf("conversation not found: %s", id)
	}
	if err != nil {
		return Conversation{}, err
	}

	c.CreatedAt = mustParseTime(createdAt)
	c.UpdatedAt = mustParseTime(updatedAt)
	c.BuyerLastReadAt = parseNullableTime(buyerLastRead)
	c.SellerLastReadAt = parseNullableTime(sellerLastRead)
	return c, nil
}

func (d *Database) CreateOrGetConversation(ctx context.Context, listingID, buyerID, sellerID string) (Conversation, error) {
	input := ConversationCreateInput{
		ListingID:         listingID,
		SellerID:          sellerID,
		ListingTitle:      listingID,
		ListingPrice:      0,
		ListingImageURL:   "",
		BuyerDisplayName:  buyerID,
		SellerDisplayName: sellerID,
	}
	summary, err := d.CreateOrGetConversationWithSnapshot(ctx, buyerID, input)
	if err != nil {
		return Conversation{}, err
	}
	return d.GetConversation(ctx, summary.ID)
}

func (d *Database) CreateOrGetConversationWithSnapshot(ctx context.Context, buyerID string, input ConversationCreateInput) (ConversationSummary, error) {
	if err := d.ensureUserExists(ctx, buyerID, buyerID); err != nil {
		return ConversationSummary{}, err
	}
	if err := d.ensureUserExists(ctx, input.SellerID, input.SellerDisplayName); err != nil {
		return ConversationSummary{}, err
	}

	now := time.Now().UTC().Format(timeLayout)
	newID := uuid.New().String()

	query := `
		INSERT INTO conversations (
			id, listing_id, buyer_id, seller_id, listing_title, listing_price, listing_image_url,
			buyer_display_name, seller_display_name, created_at, updated_at, buyer_last_read_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(listing_id, buyer_id) DO UPDATE SET
			seller_id = excluded.seller_id,
			listing_title = excluded.listing_title,
			listing_price = excluded.listing_price,
			listing_image_url = excluded.listing_image_url,
			buyer_display_name = excluded.buyer_display_name,
			seller_display_name = excluded.seller_display_name
		RETURNING id
	`

	var conversationID string
	if err := d.db.QueryRowContext(
		ctx,
		query,
		newID,
		input.ListingID,
		buyerID,
		input.SellerID,
		input.ListingTitle,
		input.ListingPrice,
		input.ListingImageURL,
		input.BuyerDisplayName,
		input.SellerDisplayName,
		now,
		now,
		now,
	).Scan(&conversationID); err != nil {
		return ConversationSummary{}, fmt.Errorf("upsert conversation query failed: %w", err)
	}

	return d.GetConversationSummary(ctx, conversationID, buyerID)
}

func (d *Database) ListConversations(ctx context.Context, userID string) ([]ConversationSummary, error) {
	query := `
		SELECT id
		FROM conversations
		WHERE buyer_id = ? OR seller_id = ?
		ORDER BY updated_at DESC
	`
	rows, err := d.db.QueryContext(ctx, query, userID, userID)
	if err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
	}
	defer rows.Close()

	summaries := make([]ConversationSummary, 0)
	for rows.Next() {
		var conversationID string
		if err := rows.Scan(&conversationID); err != nil {
			return nil, fmt.Errorf("scan conversation id: %w", err)
		}
		summary, err := d.GetConversationSummary(ctx, conversationID, userID)
		if err != nil {
			return nil, err
		}
		summaries = append(summaries, summary)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate conversations: %w", err)
	}
	return summaries, nil
}

func (d *Database) GetConversationSummary(ctx context.Context, conversationID string, userID string) (ConversationSummary, error) {
	conversation, err := d.GetConversation(ctx, conversationID)
	if err != nil {
		return ConversationSummary{}, err
	}
	return d.buildConversationSummary(ctx, conversation, userID)
}

func (d *Database) GetConversationMessages(ctx context.Context, conversationID string, queries ...MessageQuery) ([]Message, error) {
	limit := 50
	before := ""
	if len(queries) > 0 {
		if queries[0].Limit > 0 {
			limit = queries[0].Limit
		}
		before = queries[0].Before
	}

	baseQuery := `
		SELECT id, conversation_id, sender_id, message_text, created_at
		FROM messages
		WHERE conversation_id = ?
	`
	args := []any{conversationID}
	if before != "" {
		baseQuery += ` AND created_at < ?`
		args = append(args, before)
	}
	baseQuery += ` ORDER BY created_at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := d.db.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query messages: %w", err)
	}
	defer rows.Close()

	messages := make([]Message, 0)
	for rows.Next() {
		var m Message
		var createdAt string
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.MessageText, &createdAt); err != nil {
			return nil, fmt.Errorf("failed to scan message row: %w", err)
		}
		m.CreatedAt = mustParseTime(createdAt)
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error reading message rows: %w", err)
	}

	slices.Reverse(messages)
	return messages, nil
}

func (d *Database) CreateMessage(ctx context.Context, conversationID, senderID, text string) (Message, error) {
	now := time.Now().UTC().Format(timeLayout)
	id := uuid.New().String()

	if err := d.ensureUserExists(ctx, senderID, senderID); err != nil {
		return Message{}, err
	}

	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return Message{}, fmt.Errorf("begin create message tx: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO messages (id, conversation_id, sender_id, message_text, created_at) VALUES (?, ?, ?, ?, ?)`,
		id,
		conversationID,
		senderID,
		text,
		now,
	); err != nil {
		return Message{}, fmt.Errorf("insert message: %w", err)
	}

	conversation, err := d.getConversationTx(ctx, tx, conversationID)
	if err != nil {
		return Message{}, err
	}

	updateQuery := `UPDATE conversations SET updated_at = ?`
	args := []any{now}
	if senderID == conversation.BuyerID {
		updateQuery += `, buyer_last_read_at = ?`
		args = append(args, now)
	}
	if senderID == conversation.SellerID {
		updateQuery += `, seller_last_read_at = ?`
		args = append(args, now)
	}
	updateQuery += ` WHERE id = ?`
	args = append(args, conversationID)

	if _, err := tx.ExecContext(ctx, updateQuery, args...); err != nil {
		return Message{}, fmt.Errorf("update conversation after message: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return Message{}, fmt.Errorf("commit create message: %w", err)
	}

	return Message{
		ID:             id,
		ConversationID: conversationID,
		SenderID:       senderID,
		MessageText:    text,
		CreatedAt:      mustParseTime(now),
	}, nil
}

func (d *Database) MarkConversationRead(ctx context.Context, conversationID, userID string) (time.Time, error) {
	conversation, err := d.GetConversation(ctx, conversationID)
	if err != nil {
		return time.Time{}, err
	}

	now := time.Now().UTC()
	column := ""
	switch userID {
	case conversation.BuyerID:
		column = "buyer_last_read_at"
	case conversation.SellerID:
		column = "seller_last_read_at"
	default:
		return time.Time{}, fmt.Errorf("user %s is not a participant of conversation %s", userID, conversationID)
	}

	query := fmt.Sprintf(`UPDATE conversations SET %s = ? WHERE id = ?`, column)
	if _, err := d.db.ExecContext(ctx, query, now.Format(timeLayout), conversationID); err != nil {
		return time.Time{}, fmt.Errorf("mark conversation read: %w", err)
	}

	return now, nil
}

func (d *Database) GetTotalUnreadCount(ctx context.Context, userID string) (int, error) {
	summaries, err := d.ListConversations(ctx, userID)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, summary := range summaries {
		total += summary.UnreadCount
	}
	return total, nil
}

func (d *Database) BuildStreamEvent(ctx context.Context, conversationID, userID, eventType string, message *Message) (StreamEvent, error) {
	summary, err := d.GetConversationSummary(ctx, conversationID, userID)
	if err != nil {
		return StreamEvent{}, err
	}
	totalUnreadCount, err := d.GetTotalUnreadCount(ctx, userID)
	if err != nil {
		return StreamEvent{}, err
	}
	return StreamEvent{
		Type:             eventType,
		Conversation:     summary,
		Message:          message,
		TotalUnreadCount: totalUnreadCount,
	}, nil
}

func (d *Database) buildConversationSummary(ctx context.Context, conversation Conversation, userID string) (ConversationSummary, error) {
	lastMessage, err := d.getLastMessage(ctx, conversation.ID)
	if err != nil {
		return ConversationSummary{}, err
	}
	unreadCount, err := d.countUnreadMessages(ctx, conversation, userID)
	if err != nil {
		return ConversationSummary{}, err
	}

	counterpart := conversation.SellerDisplayName
	if userID == conversation.SellerID {
		counterpart = conversation.BuyerDisplayName
	}

	summary := ConversationSummary{
		ID:                     conversation.ID,
		ListingID:              conversation.ListingID,
		BuyerID:                conversation.BuyerID,
		SellerID:               conversation.SellerID,
		ListingTitle:           conversation.ListingTitle,
		ListingPrice:           conversation.ListingPrice,
		ListingImageURL:        conversation.ListingImageURL,
		CounterpartDisplayName: fallbackDisplayName(counterpart, otherParticipantID(conversation, userID)),
		UnreadCount:            unreadCount,
	}

	if lastMessage != nil {
		summary.LastMessageText = lastMessage.MessageText
		summary.LastMessageAt = lastMessage.CreatedAt
		summary.LastMessageSenderID = lastMessage.SenderID
	}

	return summary, nil
}

func (d *Database) countUnreadMessages(ctx context.Context, conversation Conversation, userID string) (int, error) {
	lastRead := ""
	switch userID {
	case conversation.BuyerID:
		if conversation.BuyerLastReadAt != nil {
			lastRead = conversation.BuyerLastReadAt.Format(timeLayout)
		}
	case conversation.SellerID:
		if conversation.SellerLastReadAt != nil {
			lastRead = conversation.SellerLastReadAt.Format(timeLayout)
		}
	default:
		return 0, fmt.Errorf("user %s is not a participant of conversation %s", userID, conversation.ID)
	}

	query := `
		SELECT COUNT(*)
		FROM messages
		WHERE conversation_id = ? AND sender_id != ?
	`
	args := []any{conversation.ID, userID}
	if lastRead != "" {
		query += ` AND created_at > ?`
		args = append(args, lastRead)
	}

	var count int
	if err := d.db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("count unread messages: %w", err)
	}
	return count, nil
}

func (d *Database) getLastMessage(ctx context.Context, conversationID string) (*Message, error) {
	query := `
		SELECT id, conversation_id, sender_id, message_text, created_at
		FROM messages
		WHERE conversation_id = ?
		ORDER BY created_at DESC
		LIMIT 1
	`
	var message Message
	var createdAt string
	err := d.db.QueryRowContext(ctx, query, conversationID).Scan(
		&message.ID,
		&message.ConversationID,
		&message.SenderID,
		&message.MessageText,
		&createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load last message: %w", err)
	}
	message.CreatedAt = mustParseTime(createdAt)
	return &message, nil
}

func (d *Database) ensureUserExists(ctx context.Context, userID, fallbackName string) error {
	if userID == "" {
		return fmt.Errorf("user id is required")
	}
	username := fallbackDisplayName(fallbackName, userID)
	_, err := d.db.ExecContext(ctx, `INSERT OR IGNORE INTO users (id, username) VALUES (?, ?)`, userID, username)
	if err != nil {
		return fmt.Errorf("ensure user exists: %w", err)
	}
	return nil
}

func (d *Database) getConversationTx(ctx context.Context, tx *sql.Tx, id string) (Conversation, error) {
	var c Conversation
	var createdAt string
	var updatedAt string
	var buyerLastRead sql.NullString
	var sellerLastRead sql.NullString

	query := `
		SELECT id, listing_id, buyer_id, seller_id, listing_title, listing_price, listing_image_url,
			buyer_display_name, seller_display_name, created_at, updated_at, buyer_last_read_at, seller_last_read_at
		FROM conversations
		WHERE id = ?
	`
	err := tx.QueryRowContext(ctx, query, id).Scan(
		&c.ID,
		&c.ListingID,
		&c.BuyerID,
		&c.SellerID,
		&c.ListingTitle,
		&c.ListingPrice,
		&c.ListingImageURL,
		&c.BuyerDisplayName,
		&c.SellerDisplayName,
		&createdAt,
		&updatedAt,
		&buyerLastRead,
		&sellerLastRead,
	)
	if err != nil {
		return Conversation{}, err
	}
	c.CreatedAt = mustParseTime(createdAt)
	c.UpdatedAt = mustParseTime(updatedAt)
	c.BuyerLastReadAt = parseNullableTime(buyerLastRead)
	c.SellerLastReadAt = parseNullableTime(sellerLastRead)
	return c, nil
}

func parseNullableTime(value sql.NullString) *time.Time {
	if !value.Valid || value.String == "" {
		return nil
	}
	parsed := mustParseTime(value.String)
	return &parsed
}

func mustParseTime(value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	parsed, err := time.Parse(timeLayout, value)
	if err == nil {
		return parsed
	}
	if fallback, fallbackErr := time.Parse("2006-01-02 15:04:05", value); fallbackErr == nil {
		return fallback.UTC()
	}
	return time.Time{}
}

func fallbackDisplayName(displayName, fallback string) string {
	if displayName != "" {
		return displayName
	}
	return fallback
}

func otherParticipantID(conversation Conversation, userID string) string {
	if userID == conversation.SellerID {
		return conversation.BuyerID
	}
	return conversation.SellerID
}
