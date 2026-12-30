package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/health"
	"github.com/alexey-dobry/medical-service/internal/pkg/jwt"
	"github.com/alexey-dobry/medical-service/internal/pkg/kafka"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger/zap"
	"github.com/alexey-dobry/medical-service/internal/pkg/postgres"
	"github.com/alexey-dobry/medical-service/internal/pkg/redis"
	"github.com/alexey-dobry/medical-service/internal/pkg/relay"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/config"
	postgres_repository "github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/repository/postgres"
	redis_repository "github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/repository/redis"
	kafka_handler "github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/transport/kafka"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/transport/rest"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/transport/rest/middleware"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/usecase"
)

type App interface {
	Run(context.Context) error
}

type closer struct {
	name string
	fn   func() error
}

type app struct {
	rest          *rest.Server
	kafkaConsumer *kafka.Consumer
	relay         *relay.Relay

	health  *health.Checker
	closers []closer

	logger          logger.Logger
	shutdownTimeout time.Duration
}

func New(cfg config.Config) *app {
	var (
		err error
	)

	logger := zap.NewLogger(cfg.Logger).WithFields("layer", "app")

	closers := make([]closer, 0)

	pg, err := postgres.New(cfg.Postgres)
	if err != nil {
		logger.Fatalf("Failed to connect to postgres: %s", err)
	}
	closers = append(closers, closer{"postgres", func() error { pg.Close(); return nil }})

	rd, err := redis.New(cfg.Redis)
	if err != nil {
		logger.Fatalf("Failed to connect to redis: %w", err)
	}
	closers = append(closers, closer{"redis", func() error { _ = rd.Close(); return nil }})

	txManager := postgres_repository.NewTxManager(pg)
	credentialsRepo := postgres_repository.NewCredentialsRepository(txManager)
	inboxRepo := postgres_repository.NewInboxRepository(txManager)
	blacklistRepo := redis_repository.NewBlacklistRepository(rd)

	jwtSigner, err := jwt.NewSigner(cfg.JWT)
	if err != nil {
		logger.Fatalf("Failed to initialize jwt signer: %w", err)
	}

	auth := usecase.NewAuth(credentialsRepo, blacklistRepo, jwtSigner)
	credentials := usecase.NewCredentials(txManager, inboxRepo, credentialsRepo)

	kafkaHandler := kafka_handler.New(credentials, logger)

	kafkaConsumer, err := kafka.NewConsumer(cfg.Consumer, []string{"auth"}, kafkaHandler.Handle, logger)
	if err != nil {
		logger.Fatalf("Failed to create kafka consumer instance: %w", err)
	}
	closers = append(closers, closer{"kafka_consumer", func() error { kafkaConsumer.Close(); return nil }})

	kafkaProducer, err := kafka.NewProducer(cfg.Producer)
	if err != nil {
		logger.Fatalf("Failed to create kafka producer instance: %w", err)
	}
	closers = append(closers, closer{"kafka_producer", func() error { kafkaProducer.Close(); return nil }})

	health := health.New(2*time.Second,
		health.Check{Name: "postgres", Critical: true, Fn: pg.Ping},
		health.Check{Name: "elasticsearch", Critical: true, Fn: pg.Ping},
	)

	health.SetReady(true)

	authMiddleware := middleware.NewValidator(jwtSigner, blacklistRepo)

	restServer := rest.New(cfg.Rest, auth, authMiddleware, jwtSigner, health, logger)

	relay := relay.NewRelay(pg, kafkaProducer, cfg.OutboxRelay, logger)

	logger.Info("app was built")

	return &app{
		rest:            restServer,
		kafkaConsumer:   kafkaConsumer,
		relay:           relay,
		health:          health,
		closers:         closers,
		logger:          logger,
		shutdownTimeout: cfg.ShutdownTimeout,
	}
}

func (a *app) Run(ctx context.Context) error {
	restListener, err := net.Listen("tcp", a.rest.GetAddress())
	if err != nil {
		return fmt.Errorf("listen REST %s: %w", a.rest.GetAddress(), err)
	}

	serveErr := make(chan error, 1)

	go func() {
		a.logger.Infof("Starting REST server at address %s...", a.rest.GetAddress())
		if err := a.rest.Listener(restListener); err != nil {
			serveErr <- fmt.Errorf("rest server: %w", err)
		}
	}()

	go func() {
		a.logger.Info("Starting kafka consumer")
		if err := a.kafkaConsumer.Run(ctx); err != nil {
			serveErr <- fmt.Errorf("kafka consumer: %w", err)
		}
	}()

	go func() {
		a.logger.Info("Starting outbox relay")
		if err := a.relay.Run(ctx); err != nil {
			serveErr <- fmt.Errorf("outbox relay: %w", err)
		}
	}()

	a.logger.Info("App is running...")

	var runErr error
	select {
	case <-ctx.Done():
		a.logger.Info("shutdown signal received")
	case runErr = <-serveErr:
		a.logger.Errorf("server failed, shutting down: %s", runErr)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.shutdownTimeout)
	defer cancel()

	return errors.Join(runErr, a.shutdown(shutdownCtx))
}
