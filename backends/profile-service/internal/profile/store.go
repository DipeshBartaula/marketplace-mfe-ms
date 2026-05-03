package profile

import (
	"context"
	"errors"
	"sync"
)

type Me struct {
	ID          string `json:"id"`
	Email       string `json:"email,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
}

type UpdateMeRequest struct {
	DisplayName *string `json:"displayName,omitempty"`
}

type Store interface {
	GetMe(ctx context.Context, userID string, email string) (Me, error)
	UpdateMe(ctx context.Context, userID string, email string, req UpdateMeRequest) (Me, error)
}

var ErrUserIDRequired = errors.New("user id is required")

type MemoryStore struct {
	mu    sync.RWMutex
	items map[string]Me
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{items: make(map[string]Me)}
}

func (s *MemoryStore) GetMe(_ context.Context, userID string, email string) (Me, error) {
	if userID == "" {
		return Me{}, ErrUserIDRequired
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	me, exists := s.items[userID]
	if !exists {
		me = Me{ID: userID, Email: email}
		s.items[userID] = me
	}
	if me.Email == "" && email != "" {
		me.Email = email
		s.items[userID] = me
	}
	return me, nil
}

func (s *MemoryStore) UpdateMe(_ context.Context, userID string, email string, req UpdateMeRequest) (Me, error) {
	if userID == "" {
		return Me{}, ErrUserIDRequired
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	me, exists := s.items[userID]
	if !exists {
		me = Me{ID: userID, Email: email}
	}

	if req.DisplayName != nil {
		me.DisplayName = *req.DisplayName
	}
	if me.Email == "" && email != "" {
		me.Email = email
	}

	s.items[userID] = me
	return me, nil
}
