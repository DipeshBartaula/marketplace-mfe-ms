package application

import (
	"context"

	"user-service/internal/user/domain"
)

type UserRepository interface {
	Upsert(ctx context.Context, u domain.User) error
	GetByID(ctx context.Context, id string) (domain.User, bool, error)
}

type ZitadelGateway interface {
	GetUserInfo(ctx context.Context, userAccessToken string) (domain.User, error)
	GetUserByID(ctx context.Context, userID string) (domain.User, error)
}
