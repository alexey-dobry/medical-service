package authmw

import (
	"context"
	"fmt"

	"github.com/alexey-dobry/medical-service/internal/pkg/jwt"
	"github.com/google/uuid"
)

// AccessParser реализуется *jwt.Verifier; интерфейс упрощает тесты.
type AccessParser interface {
	ParseAccess(token string) (jwt.Claims, error)
}

type Validator struct {
	parser  AccessParser
	revoked *RevocationList
}

func NewLocalValidator(p AccessParser, r *RevocationList) *Validator {
	return &Validator{parser: p, revoked: r}
}

func (v *Validator) ValidateAccessToken(_ context.Context, token string) (Identity, error) {
	claims, err := v.parser.ParseAccess(token)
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
