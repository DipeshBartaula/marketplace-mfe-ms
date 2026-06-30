package profile

import (
	"context"
	"fmt"
	"strings"

	"example.com/microfrontends-and-microservices/backends/profile-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/zitadeluser"
)

type ZitadelStore struct {
	userClient    *zitadeluser.Client
	avatarEnabled bool
}

func NewZitadelStore(userClient *zitadeluser.Client, avatarEnabled bool) *ZitadelStore {
	return &ZitadelStore{
		userClient:    userClient,
		avatarEnabled: avatarEnabled,
	}
}

func (s *ZitadelStore) GetMe(ctx context.Context, claims auth.Claims) (Me, error) {
	if strings.TrimSpace(claims.Subject) == "" {
		return Me{}, ErrUserIDRequired
	}

	me := Me{
		ID:    claims.Subject,
		Email: strings.TrimSpace(claims.Email),
	}
	me.AvatarURL = avatarURL(s.avatarEnabled)

	accessToken := strings.TrimSpace(claims.AccessToken)
	if accessToken == "" || s.userClient == nil || !s.userClient.Enabled() {
		return me, nil
	}

	user, err := s.userClient.GetUser(ctx, accessToken, claims.Subject)
	if err != nil {
		return me, fmt.Errorf("get user: %w", err)
	}

	applyZitadelUser(&me, user)
	return me, nil
}

func (s *ZitadelStore) UpdateMe(ctx context.Context, claims auth.Claims, req UpdateMeRequest) (Me, error) {
	if strings.TrimSpace(claims.Subject) == "" {
		return Me{}, ErrUserIDRequired
	}
	accessToken := strings.TrimSpace(claims.AccessToken)
	if accessToken == "" {
		return Me{}, ErrMissingAccessToken
	}
	if s.userClient == nil || !s.userClient.Enabled() {
		return Me{}, ErrZitadelNotConfigured
	}

	user, err := s.userClient.UpdateUser(ctx, accessToken, claims.Subject, zitadeluser.UpdateProfileRequest{
		Username:    strings.TrimSpace(req.Username),
		FirstName:   strings.TrimSpace(req.FirstName),
		LastName:    strings.TrimSpace(req.LastName),
		Nickname:    strings.TrimSpace(req.Nickname),
		DisplayName: strings.TrimSpace(req.DisplayName),
		Gender:      strings.TrimSpace(req.Gender),
		Language:    strings.TrimSpace(req.Language),
	})
	if err != nil {
		return Me{}, fmt.Errorf("update zitadel user: %w", err)
	}

	me := Me{
		ID:          firstNonEmpty(user.ID, claims.Subject),
		Email:       firstNonEmpty(user.Email, claims.Email),
		Username:    user.Username,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		Nickname:    user.Nickname,
		DisplayName: user.DisplayName,
		Gender:      user.Gender,
		Language:    user.Language,
		AvatarURL:   avatarURL(s.avatarEnabled),
	}
	return me, nil
}

func applyZitadelUser(me *Me, user zitadeluser.UserProfile) {
	me.ID = firstNonEmpty(user.ID, me.ID)
	me.Username = firstNonEmpty(user.Username, me.Username)
	me.Email = firstNonEmpty(user.Email, me.Email)
	me.FirstName = firstNonEmpty(user.FirstName, me.FirstName)
	me.LastName = firstNonEmpty(user.LastName, me.LastName)
	me.Nickname = firstNonEmpty(user.Nickname, me.Nickname)
	me.DisplayName = firstNonEmpty(user.DisplayName, me.DisplayName)
	me.Gender = firstNonEmpty(user.Gender, me.Gender)
	me.Language = firstNonEmpty(user.Language, me.Language)
}

func avatarURL(enabled bool) string {
	if !enabled {
		return ""
	}
	return "/me/avatar"
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
