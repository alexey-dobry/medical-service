package rest

import (
	"github.com/gofiber/fiber/v2"
)

func (s *Server) initRoutes() {
	s.fiberApp.Post("/auth/login", s.handleLogin())
	s.fiberApp.Post("/auth/logout", s.middleware.RequireRefreshJWT(), s.middleware.RequireAccessJWT(), s.middleware.ParseAccessJWT(), s.middleware.ParseRefreshJWT(), s.handleLogout())
	s.fiberApp.Post("/auth/refresh", s.middleware.RequireRefreshJWT(), s.middleware.ParseRefreshJWT(), s.middleware.IsRefreshTokenBlacklisted(), s.handleRefresh())
	s.fiberApp.Get("/healthz", func(ctx *fiber.Ctx) error {
		return ctx.JSON(fiber.Map{"status": "ok"})
	})
	s.fiberApp.Get("/readyz", s.handleReadinessCheck())
	s.fiberApp.Get("/.well-known/jwks.json", func(c *fiber.Ctx) error {
		c.Set("Cache-Control", "public, max-age=300")
		return c.JSON(s.jwtSigner.JWKS())
	})
}
