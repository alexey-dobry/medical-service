package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/jwt"
	pkg_model "github.com/alexey-dobry/medical-service/internal/pkg/model"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/domain/utils"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/repository"
)

var (
	ErrNotFound            = errors.New("Credentials not found")
	ErrPasswordDidNotMatch = errors.New("Password does not match database entry")
)

type Auth struct {
	credentialsRepo repository.Credentials
	blacklistRepo   repository.Blacklist
	jwtSigner       *jwt.Signer
}

func NewAuth(
	cr repository.Credentials,
	br repository.Blacklist,
	js *jwt.Signer,
) *Auth {
	return &Auth{
		credentialsRepo: cr,
		blacklistRepo:   br,
		jwtSigner:       js,
	}
}

func (a *Auth) Login(ctx context.Context, email, password string) (string, string, error) {
	credentials, err := a.credentialsRepo.GetOneByMail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return "", "", ErrNotFound
	} else if err != nil {
		return "", "", fmt.Errorf("Failed to get credentials: %w", err)
	}

	if !utils.CheckPasswordHash(password, credentials.PasswordHash) {
		return "", "", ErrPasswordDidNotMatch
	}

	pair, err := a.jwtSigner.GeneratePair(credentials.UserID, credentials.Role)
	if err != nil {
		return "", "", fmt.Errorf("generate jwt pair: %w", err)
	}
	return pair.AccessToken, pair.RefreshToken, nil
}

type LogoutDTO struct {
	RefreshID        string
	RefreshExpiresAt time.Time
}

func (a *Auth) Logout(ctx context.Context, req LogoutDTO) error {
	err := a.blacklistRepo.BlacklistAccessToken(ctx, req.RefreshID, time.Until(req.RefreshExpiresAt))
	if err != nil {
		return fmt.Errorf("blacklist refresh token: %w", err)
	}

	return nil
}

type RefreshDTO struct {
	AccessID         string
	RefreshID        string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
	UserID           string
	UserRole         string
}

func (a *Auth) Refresh(ctx context.Context, req RefreshDTO) (string, string, error) {
	if err := a.blacklistRepo.BlacklistRefreshToken(ctx, req.RefreshID, time.Until(req.RefreshExpiresAt)); err != nil {
		return "", "", fmt.Errorf("blacklist refresh token: %w", err)
	}

	if err := a.blacklistRepo.BlacklistAccessToken(ctx, req.AccessID, time.Until(req.AccessExpiresAt)); err != nil {
		return "", "", fmt.Errorf("blacklist access token: %w", err)
	}

	role, ok := pkg_model.ParseRole(req.UserRole)
	if !ok {
		return "", "", fmt.Errorf("failed to parse role")
	}

	pair, err := a.jwtSigner.GeneratePair(req.UserID, role)
	if err != nil {
		return "", "", fmt.Errorf("generate jwt pair: %w", err)
	}

	return pair.AccessToken, pair.RefreshToken, nil
}
