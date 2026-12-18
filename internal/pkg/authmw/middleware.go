package authmw

import (
	"context"
	"errors"

	"github.com/alexey-dobry/medical-service/internal/pkg/model"
	"github.com/gofiber/fiber/v2"
)

const cookieName = "accessToken"

// TokenValidator — любая стратегия проверки: локальная (LocalValidator)
// или удалённая через gRPC (fallback в user_service).
type TokenValidator interface {
	ValidateAccessToken(ctx context.Context, token string) (Identity, error)
}

func ValidateJWT(validator TokenValidator) fiber.Handler {
	return func(c *fiber.Ctx) error {
		tokenString := c.Cookies(cookieName)
		if tokenString == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing access token"})
		}

		identity, err := validator.ValidateAccessToken(c.UserContext(), tokenString)
		if errors.Is(err, ErrInvalidToken) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid or expired token"})
		} else if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to validate token"})
		}

		c.Locals(identityKey{}, identity)
		return c.Next()
	}
}

func RequireRole(roles ...model.Role) fiber.Handler {
	return func(c *fiber.Ctx) error {
		identity, err := IdentityFrom(c)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
		}
		for _, role := range roles {
			if identity.Role == role {
				return c.Next()
			}
		}
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "insufficient role"})
	}
}
