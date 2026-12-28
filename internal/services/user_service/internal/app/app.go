package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/authmw"
	"github.com/alexey-dobry/medical-service/internal/pkg/health"
	"github.com/alexey-dobry/medical-service/internal/pkg/jwt"
	"github.com/alexey-dobry/medical-service/internal/pkg/jwt/keyfetch"
	"github.com/alexey-dobry/medical-service/internal/pkg/kafka"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger/zap"
	"github.com/alexey-dobry/medical-service/internal/pkg/postgres"
	"github.com/alexey-dobry/medical-service/internal/pkg/relay"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/config"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository/elasticsearch"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository/minio"
	postgres_repository "github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository/postgres"
	kafka_handler "github.com/alexey-dobry/medical-service/internal/services/user_service/internal/transport/kafka"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/transport/rest"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/usecase"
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

	mnDB, mnPresigner, err := connectToMinio(cfg.Minio, logger)
	if err != nil {
		logger.Fatalf("Failed to connect to redis: %s", err)
	}

	el, err := connectToElasticsearch(cfg.Elasticsearch, logger)
	if err != nil {
		logger.Fatalf("Failed to connect to elasticsearch: %s", err)
	}
	closers = append(closers, closer{"elasticsearch", func() error { _ = el.Close(); return nil }})

	txManager := postgres_repository.NewTxManager(pg)
	userRepo := postgres_repository.NewUserRepository(txManager, logger)
	metaRepo := postgres_repository.NewMetaRepository(txManager, logger)
	inboxRepo := postgres_repository.NewInboxRepository(txManager, logger)
	searchRepo := elasticsearch.NewSearchRepository(el, logger, cfg.Elasticsearch.DoctorIndex)
	photoRepo := minio.NewPhotoRepository(mnDB, mnPresigner, logger, cfg.Minio.Bucket, cfg.Minio.URLExpiry)

	registration := usecase.NewRegistrationService(txManager, userRepo, metaRepo, searchRepo)
	profile := usecase.NewProfileService(txManager, userRepo)
	photo := usecase.NewPhotoService(photoRepo, metaRepo)
	doctorDirectory := usecase.NewDoctorDirectory(txManager, userRepo, searchRepo)
	doctorAdmin := usecase.NewDoctorAdmin(txManager, userRepo, searchRepo)
	activation := usecase.NewActivation(txManager, inboxRepo, userRepo, searchRepo)

	kafkaHandler := kafka_handler.New(activation, logger)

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

	verifier := jwt.NewVerifier(keyfetch.HTTP(cfg.JWKS.URL, cfg.JWKS.Timeout), cfg.JWTVerifier)
	revocationList := authmw.NewRevocationList()
	tokenValidator := authmw.NewValidator(verifier, revocationList)

	restServer := rest.New(logger, registration, photo, profile, doctorDirectory, doctorAdmin, tokenValidator, health, cfg.Rest)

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
		if err := a.rest.Run(ctx, restListener); err != nil {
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
