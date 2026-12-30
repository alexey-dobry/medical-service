package rest

import (
	"context"
	"net"

	"github.com/alexey-dobry/medical-service/internal/pkg/health"
	"github.com/alexey-dobry/medical-service/internal/pkg/jwt"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/transport/rest/middleware"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

type JWKSHandler interface {
	JWKS() jwt.JWKS
}

type Server struct {
	fiberApp *fiber.App

	logger        logger.Logger
	auth          *usecase.Auth
	middleware    *middleware.Auth
	healthChecker *health.Checker
	jwtSigner     *jwt.Signer

	secureCookies bool
	address       string
}

func New(
	cfg Config,

	auth *usecase.Auth,
	middleware *middleware.Auth,
	jwtSigner *jwt.Signer,
	health *health.Checker,
	logger logger.Logger,
) *Server {
	fiberApp := fiber.New(fiber.Config{
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	})

	s := &Server{
		fiberApp: fiberApp,

		logger:        logger.WithFields("layer", "rest server"),
		auth:          auth,
		middleware:    middleware,
		jwtSigner:     jwtSigner,
		healthChecker: health,
		secureCookies: !cfg.InsecureCookies,
	}

	s.initRoutes()

	return s
}

func (s *Server) Listener(listener net.Listener) error {
	return s.fiberApp.Listener(listener)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.fiberApp.ShutdownWithContext(ctx)
}

func (s *Server) GetAddress() string {
	return s.address
}
