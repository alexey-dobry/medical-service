package repository

//go:generate mockgen -source=repository.go -destination=mocks/repository_mock.go -package=mocks

import (
	"context"
	"time"

	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/domain/model"
)

type InboxRepository interface {
	Claim(ctx context.Context, consumer string, eventID string) (bool, error)
}

type Credentials interface {
	Add(ctx context.Context, userCredentials model.Credentials) error

	GetOneByMail(ctx context.Context, email string) (model.Credentials, error)

	GetOneByUserID(ctx context.Context, userID string) (model.Credentials, error)

	Delete(ctx context.Context, id string) error
}

type Blacklist interface {
	BlacklistAccessToken(ctx context.Context, jti string, expiresIn time.Duration) error

	IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error)

	BlacklistRefreshToken(ctx context.Context, jti string, expiresIn time.Duration) error

	IsRefreshTokenBlacklisted(ctx context.Context, jti string) (bool, error)
}
