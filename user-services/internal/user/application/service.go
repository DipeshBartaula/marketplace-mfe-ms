package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"user-service/internal/user/domain"
)

var ErrAdminNotConfigured = errors.New("admin not configured")

type Deps struct {
	Users        UserRepository
	Zitadel      ZitadelGateway
	AdminEnabled bool
}

type Service struct {
	users        UserRepository
	zitadel      ZitadelGateway
	adminEnabled bool
}

func NewService(d Deps) *Service {
	return &Service{
		users:        d.Users,
		zitadel:      d.Zitadel,
		adminEnabled: d.AdminEnabled,
	}
}

func (s *Service) GetMe(ctx context.Context, userAccessToken string) (domain.User, error) {
	userAccessToken = strings.TrimSpace(userAccessToken)
	if userAccessToken == "" {
		return domain.User{}, errors.New("missing access token")
	}

	u, err := s.zitadel.GetUserInfo(ctx, userAccessToken)
	if err != nil {
		return domain.User{}, err
	}
	if u.ID == "" {
		return domain.User{}, errors.New("zitadel returned empty user id")
	}
	u.UpdatedAt = time.Now().UTC()
	_ = s.users.Upsert(ctx, u)
	return u, nil
}

func (s *Service) GetUserByIDAdmin(ctx context.Context, userID string) (domain.User, error) {
	if !s.adminEnabled {
		return domain.User{}, ErrAdminNotConfigured
	}

	userID = strings.TrimSpace(userID)
	if userID == "" {
		return domain.User{}, errors.New("missing user id")
	}

	u, err := s.zitadel.GetUserByID(ctx, userID)
	if err != nil {
		return domain.User{}, err
	}
	if u.ID == "" {
		return domain.User{}, errors.New("zitadel returned empty user id")
	}
	u.UpdatedAt = time.Now().UTC()
	_ = s.users.Upsert(ctx, u)
	return u, nil
}
