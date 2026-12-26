package rest

import (
	"errors"

	"github.com/alexey-dobry/medical-service/internal/pkg/jwt"
	"github.com/alexey-dobry/medical-service/internal/pkg/validator"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/transport/rest/middleware"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

func (s *RESTServer) handleLogin() fiber.Handler {
	type loginDTO struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required"`
	}

	return func(c *fiber.Ctx) error {
		var req loginDTO

		err := c.BodyParser(&req)
		if err != nil {
			return c.SendStatus(fiber.StatusBadRequest)
		}

		err = validator.V.Struct(req)
		if err != nil {
			return c.SendStatus(fiber.StatusBadRequest)
		}

		accessToken, refreshToken, err := s.auth.Login(c.UserContext(), req.Email, req.Password)
		if errors.Is(err, usecase.ErrNotFound) || errors.Is(err, usecase.ErrPasswordDidNotMatch) {
			return c.SendStatus(fiber.StatusUnauthorized)
		} else if err != nil {
			s.logger.Errorf("Failed to login user: %w", err)
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		s.setTokenCookies(c, accessToken, refreshToken)

		return c.SendStatus(fiber.StatusOK)
	}
}

func (s *RESTServer) handleLogout() fiber.Handler {
	return func(c *fiber.Ctx) error {
		val := c.Locals(middleware.RefreshClaimsKey{})

		refreshCalims, ok := val.(jwt.Claims)
		if !ok {
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		req := usecase.LogoutDTO{
			RefreshID:        refreshCalims.ID,
			RefreshExpiresAt: refreshCalims.ExpiresAt.Time,
		}

		err := s.auth.Logout(c.UserContext(), req)
		if errors.Is(err, jwt.ErrTokenExpired) {
			return c.SendStatus(fiber.StatusUnauthorized)
		} else if err != nil {
			s.logger.Errorf("Failed to complete logut: %w", err)
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		clearTokenCookies(c)

		return c.SendStatus(fiber.StatusOK)
	}
}

func (s *RESTServer) handleRefresh() fiber.Handler {
	return func(c *fiber.Ctx) error {
		val := c.Locals(middleware.RefreshClaimsKey{})

		refreshCalims, ok := val.(jwt.Claims)
		if !ok {
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		val = c.Locals(middleware.AccessClaimsKey{})

		accessClaims, ok := val.(jwt.Claims)
		if !ok {
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		req := usecase.RefreshDTO{
			AccessID:         accessClaims.ID,
			RefreshID:        refreshCalims.ID,
			AccessExpiresAt:  accessClaims.ExpiresAt.Time,
			RefreshExpiresAt: refreshCalims.ExpiresAt.Time,
			UserID:           refreshCalims.UserID(),
			UserRole:         string(refreshCalims.Role),
		}

		newAccessToken, newRefreshToken, err := s.auth.Refresh(c.UserContext(), req)
		if err != nil {
			s.logger.Errorf("Failed to refresh tokens: %w", err)
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		s.setTokenCookies(c, newAccessToken, newRefreshToken)

		return c.SendStatus(fiber.StatusOK)
	}
}

func (s *RESTServer) setTokenCookies(c *fiber.Ctx, accessToken, refreshToken string) {
	c.Cookie(&fiber.Cookie{
		Name:     "refreshToken",
		Value:    refreshToken,
		HTTPOnly: true,
		Secure:   s.secureCookies,
		SameSite: "Strict",
		Path:     "/auth",
	})

	c.Cookie(&fiber.Cookie{
		Name:     "accessToken",
		Value:    accessToken,
		HTTPOnly: true,
		Secure:   s.secureCookies,
		SameSite: "Strict",
		Path:     "/",
	})
}

func clearTokenCookies(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:   "accessToken",
		Value:  "",
		MaxAge: -1,
		Path:   "/",
	})
	c.Cookie(&fiber.Cookie{
		Name:   "refreshToken",
		Value:  "",
		MaxAge: -1,
		Path:   "/auth",
	})
}
