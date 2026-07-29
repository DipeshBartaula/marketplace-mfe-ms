package profile

import (
	"context"
	"errors"
	"strings"
	"sync"

	"example.com/microfrontends-and-microservices/backends/profile-service/internal/auth"
)

type Me struct {
	ID          string `json:"id"`
	Username    string `json:"username,omitempty"`
	Email       string `json:"email,omitempty"`
	FirstName   string `json:"firstName,omitempty"`
	LastName    string `json:"lastName,omitempty"`
	Nickname    string `json:"nickname,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	Gender      string `json:"gender,omitempty"`
	Language    string `json:"language,omitempty"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
}

type UpdateMeRequest struct {
	Username    string `json:"username"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	Nickname    string `json:"nickname"`
	DisplayName string `json:"displayName"`
	Gender      string `json:"gender"`
	Language    string `json:"language"`
}

type Store interface {
	GetMe(ctx context.Context, claims auth.Claims) (Me, error)
	UpdateMe(ctx context.Context, claims auth.Claims, req UpdateMeRequest) (Me, error)
}

var (
	ErrUserIDRequired     = errors.New("user id is required")
	ErrMissingAccessToken = errors.New("access token is required for profile updates")
	ErrZitadelNotConfigured = errors.New("zitadel is not configured")
)

type MemoryStore struct {
	mu            sync.RWMutex
	items         map[string]Me
	avatarEnabled bool
}

func NewMemoryStore(avatarEnabled bool) *MemoryStore {
	return &MemoryStore{
		items:         make(map[string]Me),
		avatarEnabled: avatarEnabled,
	}
}

func (s *MemoryStore) GetMe(_ context.Context, claims auth.Claims) (Me, error) {
	if claims.Subject == "" {
		return Me{}, ErrUserIDRequired
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	me, exists := s.items[claims.Subject]
	if !exists {
		me = Me{ID: claims.Subject, Email: claims.Email}
		s.items[claims.Subject] = me
	}
	if me.Email == "" && claims.Email != "" {
		me.Email = claims.Email
		s.items[claims.Subject] = me
	}
	me.AvatarURL = SyntheticAvatarURL(s.avatarEnabled)
	return me, nil
}

func (s *MemoryStore) UpdateMe(_ context.Context, claims auth.Claims, req UpdateMeRequest) (Me, error) {
	if claims.Subject == "" {
		return Me{}, ErrUserIDRequired
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	me, exists := s.items[claims.Subject]
	if !exists {
		me = Me{ID: claims.Subject, Email: claims.Email}
	}

	applyUpdate(&me, req)
	if me.Email == "" && claims.Email != "" {
		me.Email = claims.Email
	}

	me.AvatarURL = SyntheticAvatarURL(s.avatarEnabled)
	s.items[claims.Subject] = me
	return me, nil
}

func SyntheticAvatarURL(enabled bool) string {
	if !enabled {
		return ""
	}
	return "/me/avatar"
}

func applyUpdate(me *Me, req UpdateMeRequest) {
	if value := strings.TrimSpace(req.DisplayName); value != "" {
		me.DisplayName = value
	}
	if value := strings.TrimSpace(req.Username); value != "" {
		me.Username = value
	}
	if value := strings.TrimSpace(req.FirstName); value != "" {
		me.FirstName = value
	}
	if value := strings.TrimSpace(req.LastName); value != "" {
		me.LastName = value
	}
	if value := strings.TrimSpace(req.Nickname); value != "" {
		me.Nickname = value
	}
	if value := strings.TrimSpace(req.Gender); value != "" {
		me.Gender = value
	}
	if value := strings.TrimSpace(req.Language); value != "" {
		me.Language = value
	}
}
