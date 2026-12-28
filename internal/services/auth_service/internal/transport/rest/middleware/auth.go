package middleware

import (
	"context"
	"errors"

	"github.com/alexey-dobry/medical-service/internal/pkg/jwt"
	"github.com/gofiber/fiber/v2"
)

type AccessClaimsKey struct{}

type RefreshClaimsKey struct{}

type JWTParser interface {
	ParseAccess(token string) (jwt.Claims, error)
	ParseRefresh(token string) (jwt.Claims, error)
}

type BlacklistRepo interface {
	IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error)
	IsRefreshTokenBlacklisted(ctx context.Context, jti string) (bool, error)
}

type Auth struct {
	parser    JWTParser
	blacklist BlacklistRepo
}

func NewValidator(p JWTParser, b BlacklistRepo) *Auth {
	return &Auth{parser: p, blacklist: b}
}

func (a *Auth) RequireAccessJWT() fiber.Handler {
	return func(c *fiber.Ctx) error {
		accessToken := c.Cookies("accessToken")
		if accessToken == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing access token"})
		}

		return c.Next()
	}
}

func (a *Auth) RequireRefreshJWT() fiber.Handler {
	return func(c *fiber.Ctx) error {
		refreshToken := c.Cookies("refreshToken")
		if refreshToken == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing refresh token"})
		}
		return c.Next()
	}
}

func (a *Auth) ParseAccessJWT() fiber.Handler {
	return func(c *fiber.Ctx) error {
		accessClaims, err := a.parser.ParseAccess(c.Cookies("accessToken"))
		if errors.Is(err, jwt.ErrTokenInvalid) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})
		} else if errors.Is(err, jwt.ErrTokenExpired) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "expired token"})
		} else if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to validate token"})
		}

		c.Locals(AccessClaimsKey{}, accessClaims)

		return c.Next()
	}
}

func (a *Auth) ParseRefreshJWT() fiber.Handler {
	return func(c *fiber.Ctx) error {
		refreshClaims, err := a.parser.ParseRefresh(c.Cookies("refreshToken"))
		if errors.Is(err, jwt.ErrTokenInvalid) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})
		} else if errors.Is(err, jwt.ErrTokenExpired) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "expired token"})
		} else if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to validate token"})
		}

		c.Locals(RefreshClaimsKey{}, refreshClaims)

		return c.Next()
	}
}

func (a *Auth) IsRefreshTokenBlacklisted() fiber.Handler {
	return func(c *fiber.Ctx) error {
		val := c.Locals(RefreshClaimsKey{})

		refreshCalims, ok := val.(jwt.Claims)
		if !ok {
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		isBlacklisted, err := a.blacklist.IsRefreshTokenBlacklisted(c.UserContext(), refreshCalims.ID)
		if err != nil {
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		if isBlacklisted {
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		return c.Next()
	}
}
