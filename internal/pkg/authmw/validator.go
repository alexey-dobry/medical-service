package authmw

import (
	"context"
	"fmt"

	"github.com/alexey-dobry/medical-service/internal/pkg/jwt"
	"github.com/google/uuid"
)

// AccessParser реализуется *jwt.Verifier; интерфейс упрощает тесты.
type AccessParser interface {
	ParseAccess(ctx context.Context, token string) (jwt.Claims, error)
}

type Validator struct {
	parser  AccessParser
	revoked *RevocationList
}

func NewValidator(p AccessParser, r *RevocationList) *Validator {
	return &Validator{parser: p, revoked: r}
}

func (v *Validator) ValidateAccessToken(ctx context.Context, token string) (Identity, error) {
	claims, err := v.parser.ParseAccess(ctx, token)
	if err != nil {
		return Identity{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}
	if v.revoked != nil && v.revoked.Has(claims.ID) {
		return Identity{}, fmt.Errorf("%w: token revoked", ErrInvalidToken)
	}

	userID, err := uuid.Parse(claims.UserID())
	if err != nil {
		return Identity{}, fmt.Errorf("%w: bad sub: %w", ErrInvalidToken, err)
	}

	return Identity{UserID: userID, Role: claims.Role}, nil
}

func (v *Validator) StartCleanupLoop(ctx context.Context) error {
	return v.revoked.Run(ctx)
}

func (v *Validator) StopCleanupLoop(ctx context.Context) error {
	return v.revoked.Stop(ctx)
}
