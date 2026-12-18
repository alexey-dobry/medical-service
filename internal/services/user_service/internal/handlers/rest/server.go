package rest

import (
	"context"
	"net"

	"github.com/alexey-dobry/medical-service/internal/pkg/health"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/handlers/rest/middleware"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

type RESTServer struct {
	fiberApp        *fiber.App
	registration    *usecase.Registration
	photo           *usecase.Photo
	profile         *usecase.Profile
	doctorDirectory *usecase.DoctorDirectory
	doctorAdmin     *usecase.DoctorAdmin

	tokenValidator middleware.TokenValidator

	logger logger.Logger

	healthChecker *health.Checker

	secureCookies bool
}

func New(
	logger logger.Logger,
	registration *usecase.Registration,
	tokenValidator middleware.TokenValidator,
	health *health.Checker,
	cfg Config,
) *RESTServer {
	fiberApp := fiber.New(fiber.Config{
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	})

	s := &RESTServer{
		fiberApp:         fiberApp,
		registration:     registration,
		middlewareConfig: cfg.MiddlewareConfig,
		tokenValidator:   tokenValidator,
		logger:           logger.WithFields("layer", "rest server"),
		healthChecker:    health,
		secureCookies:    !cfg.InsecureCookies,
	}

	s.initRoutes()

	return s
}

func (s *RESTServer) Listener(listener net.Listener) error {
	return s.fiberApp.Listener(listener)
}

func (s *RESTServer) setAuthCookies(c *fiber.Ctx, accessToken, refreshToken string) {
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

func (s *RESTServer) Shutdown(ctx context.Context) error {
	return s.fiberApp.ShutdownWithContext(ctx)
}
