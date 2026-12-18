package authmw

import (
	"errors"

	"github.com/alexey-dobry/medical-service/internal/pkg/model"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrNoIdentity   = errors.New("no identity in request context")
)

type Identity struct {
	UserID uuid.UUID
	Role   model.Role
}

type identityKey struct{}

func IdentityFrom(c *fiber.Ctx) (Identity, error) {
	identity, ok := c.Locals(identityKey{}).(Identity)
	if !ok {
		return Identity{}, ErrNoIdentity
	}
	return identity, nil
}
