package profile

import (
	"context"
	"fmt"
	"strings"

	"example.com/microfrontends-and-microservices/backends/profile-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/oidc"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/zitadeluser"
)

type ZitadelStore struct {
	userClient    *zitadeluser.Client
	userInfo      *oidc.UserInfoClient
	avatarEnabled bool
}

func NewZitadelStore(userClient *zitadeluser.Client, userInfo *oidc.UserInfoClient, avatarEnabled bool) *ZitadelStore {
	return &ZitadelStore{
		userClient:    userClient,
		userInfo:      userInfo,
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
	if accessToken == "" || s.userInfo == nil || !s.userInfo.Enabled() {
		return me, nil
	}

	userInfo, err := s.userInfo.FetchUserInfo(ctx, accessToken)
	if err != nil {
		return me, fmt.Errorf("fetch userinfo: %w", err)
	}

	applyUserInfo(&me, userInfo)
	return me, nil
}

func (s *ZitadelStore) UpdateMe(ctx context.Context, claims auth.Claims, req UpdateMeRequest) (Me, error) {
	if strings.TrimSpace(claims.Subject) == "" {
		return Me{}, ErrUserIDRequired
	}
	if s.userClient == nil || !s.userClient.Enabled() {
		return Me{}, ErrZitadelNotConfigured
	}

	updateReq := zitadeluser.UpdateProfileRequest{
		Username:    strings.TrimSpace(req.Username),
		FirstName:   strings.TrimSpace(req.FirstName),
		LastName:    strings.TrimSpace(req.LastName),
		Nickname:    strings.TrimSpace(req.Nickname),
		DisplayName: strings.TrimSpace(req.DisplayName),
		Gender:      strings.TrimSpace(req.Gender),
		Language:    strings.TrimSpace(req.Language),
	}

	if err := s.userClient.UpdateHumanUser(ctx, claims.Subject, updateReq); err != nil {
		return Me{}, fmt.Errorf("update zitadel user: %w", err)
	}

	me := Me{
		ID:          claims.Subject,
		Email:       strings.TrimSpace(claims.Email),
		Username:    firstNonEmpty(updateReq.Username),
		FirstName:   firstNonEmpty(updateReq.FirstName),
		LastName:    firstNonEmpty(updateReq.LastName),
		Nickname:    firstNonEmpty(updateReq.Nickname),
		DisplayName: firstNonEmpty(updateReq.DisplayName),
		Gender:      firstNonEmpty(updateReq.Gender),
		Language:    firstNonEmpty(updateReq.Language),
		AvatarURL:   avatarURL(s.avatarEnabled),
	}
	return me, nil
}

func applyUserInfo(me *Me, userInfo oidc.UserInfo) {
	me.Username = firstNonEmpty(userInfo.PreferredUsername, me.Username)
	me.Email = firstNonEmpty(userInfo.Email, me.Email)
	me.FirstName = firstNonEmpty(userInfo.GivenName, me.FirstName)
	me.LastName = firstNonEmpty(userInfo.FamilyName, me.LastName)
	me.Nickname = firstNonEmpty(userInfo.Nickname, me.Nickname)
	me.DisplayName = firstNonEmpty(userInfo.Name, me.DisplayName, userInfo.PreferredUsername)
	me.Gender = firstNonEmpty(userInfo.Gender, me.Gender)
	me.Language = firstNonEmpty(userInfo.Locale, me.Language)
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
