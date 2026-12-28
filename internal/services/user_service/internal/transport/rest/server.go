package rest

import (
	"context"
	"fmt"
	"net"

	"github.com/alexey-dobry/medical-service/internal/pkg/authmw"
	"github.com/alexey-dobry/medical-service/internal/pkg/health"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

type Server struct {
	fiberApp *fiber.App

	registration    *usecase.Registration
	photo           *usecase.Photo
	profile         *usecase.Profile
	doctorDirectory *usecase.DoctorDirectory
	doctorAdmin     *usecase.DoctorAdmin

	tokenValidator authmw.TokenValidator

	logger        logger.Logger
	healthChecker *health.Checker

	secureCookies bool
	address       string
}

func New(
	logger logger.Logger,
	registration *usecase.Registration,
	photo *usecase.Photo,
	profile *usecase.Profile,
	doctorDirectory *usecase.DoctorDirectory,
	doctorAdmin *usecase.DoctorAdmin,
	tokenValidator authmw.TokenValidator,
	health *health.Checker,
	cfg Config,
) *Server {
	fiberApp := fiber.New(fiber.Config{
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	})

	s := &Server{
		fiberApp:        fiberApp,
		registration:    registration,
		photo:           photo,
		profile:         profile,
		doctorDirectory: doctorDirectory,
		doctorAdmin:     doctorAdmin,
		tokenValidator:  tokenValidator,
		logger:          logger.WithFields("layer", "rest server"),
		healthChecker:   health,
		secureCookies:   !cfg.InsecureCookies,
		address:         fmt.Sprintf(":%d", cfg.Port),
	}

	s.initRoutes()

	return s
}

func (s *Server) Run(ctx context.Context, listener net.Listener) error {
	_ = s.tokenValidator.StartCleanupLoop(ctx)

	return s.fiberApp.Listener(listener)
}

func (s *Server) Shutdown(ctx context.Context) error {
	_ = s.tokenValidator.StopCleanupLoop(ctx)

	return s.fiberApp.ShutdownWithContext(ctx)
}

func (s *Server) GetAddress() string {
	return s.address
}
