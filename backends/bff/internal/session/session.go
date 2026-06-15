package session

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"
)

var ErrNotFound = errors.New("session not found")

type Record struct {
	ID           string    `json:"id"`
	Subject      string    `json:"subject"`
	Email        string    `json:"email"`
	DisplayName  string    `json:"displayName"`
	FirstName    string    `json:"firstName"`
	LastName     string    `json:"lastName"`
	Nickname     string    `json:"nickname"`
	Gender       string    `json:"gender"`
	Language     string    `json:"language"`
	Scope        string    `json:"scope"`
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	IDToken      string    `json:"idToken"`
	CSRFToken    string    `json:"csrfToken"`
	CreatedAt    time.Time `json:"createdAt"`
	LastSeenAt   time.Time `json:"lastSeenAt"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

type Store interface {
	Save(ctx context.Context, record Record) error
	Get(ctx context.Context, sessionID string) (Record, error)
	Delete(ctx context.Context, sessionID string) error
}

type Manager struct {
	store       Store
	idleTTL     time.Duration
	absoluteTTL time.Duration
	now         func() time.Time
}

func NewManager(store Store, idleTTL time.Duration, absoluteTTL time.Duration) *Manager {
	return &Manager{
		store:       store,
		idleTTL:     idleTTL,
		absoluteTTL: absoluteTTL,
		now:         time.Now,
	}
}

func (m *Manager) Create(ctx context.Context, subject string, email string, displayName string, firstName string, lastName string, nickname string, gender string, language string, scope string, accessToken string, refreshToken string, idToken string) (Record, error) {
	now := m.now().UTC()
	record := Record{
		ID:           randomToken(32),
		Subject:      subject,
		Email:        email,
		DisplayName:  displayName,
		FirstName:    firstName,
		LastName:     lastName,
		Nickname:     nickname,
		Gender:       gender,
		Language:     language,
		Scope:        scope,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		IDToken:      idToken,
		CSRFToken:    randomToken(32),
		CreatedAt:    now,
		LastSeenAt:   now,
		ExpiresAt:    now.Add(m.absoluteTTL),
	}
	if err := m.store.Save(ctx, record); err != nil {
		return Record{}, err
	}
	return record, nil
}

func (m *Manager) Get(ctx context.Context, sessionID string) (Record, error) {
	record, err := m.store.Get(ctx, sessionID)
	if err != nil {
		return Record{}, err
	}
	now := m.now().UTC()
	if now.After(record.ExpiresAt) || now.After(record.LastSeenAt.Add(m.idleTTL)) {
		_ = m.store.Delete(ctx, record.ID)
		return Record{}, ErrNotFound
	}
	record.LastSeenAt = now
	if err := m.store.Save(ctx, record); err != nil {
		return Record{}, err
	}
	return record, nil
}

func (m *Manager) Delete(ctx context.Context, sessionID string) error {
	return m.store.Delete(ctx, sessionID)
}

func (m *Manager) UpdateTokens(ctx context.Context, sessionID string, accessToken string, refreshToken string) (Record, error) {
	record, err := m.Get(ctx, sessionID)
	if err != nil {
		return Record{}, err
	}
	record.AccessToken = accessToken
	if refreshToken != "" {
		record.RefreshToken = refreshToken
	}
	if err := m.store.Save(ctx, record); err != nil {
		return Record{}, err
	}
	return record, nil
}

func randomToken(size int) string {
	buf := make([]byte, size)
	_, _ = rand.Read(buf)
	return base64.RawURLEncoding.EncodeToString(buf)
}
