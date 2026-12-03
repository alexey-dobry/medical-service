package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/health"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger/zap"
	grpcClient "github.com/alexey-dobry/medical-service/internal/services/user_service/internal/client/grpc"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/config"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/server/rest"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/server/rest/middleware"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/service"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/store/user"
)

type App interface {
	Run(context.Context) error
}

type closer struct {
	name string
	fn   func() error
}

func (a *app) onShutdown(name string, fn func() error) {
	a.closers = append(a.closers, closer{name: name, fn: fn})
}

type app struct {
	RESTServer        *rest.RESTServer
	RESTServerAddress string

	health  *health.Checker
	closers []closer

	logger          logger.Logger
	shutdownTimeout time.Duration
}

func New(cfg config.Config) App {
	var (
		a   app
		err error
	)

	a.logger = zap.NewLogger(cfg.Logger).WithFields("layer", "app")

	a.RESTServerAddress = fmt.Sprintf(":%d", cfg.REST.Port)
	a.shutdownTimeout = cfg.ShutdownTimeout

	pg, err := connectToPostgres(cfg.Store.Postgres, a.logger)
	if err != nil {
		a.logger.Fatalf("Failed to connect to postgres: %s", err)
	}
	a.onShutdown("postgres", func() error { pg.Close(); return nil })

	mnDB, mnPresigner, err := connectToMinio(cfg.Store.Minio, a.logger)
	if err != nil {
		a.logger.Fatalf("Failed to connect to redis: %s", err)
	}

	el, err := connectToElasticsearch(cfg.Store.Elasticsearch.ElasticsearchConfig, cfg.Store.Elasticsearch.DoctorIndex, a.logger)
	if err != nil {
		a.logger.Fatalf("Failed to connect to elasticsearch: %s", err)
	}
	a.onShutdown("elasticsearch", func() error { el.Close(); return nil })

	a.health = health.New(2*time.Second,
		health.Check{Name: "postgres", Critical: true, Fn: pg.Ping},
		health.Check{Name: "elasticsearch", Critical: true, Fn: pg.Ping},
	)

	a.health.SetReady(true)

	store, err := user.New(cfg.Store, a.logger, pg, mnDB, mnPresigner, el)
	if err != nil {
		a.logger.Fatalf("Failed to create store instance: %s", err)
	}

	authClient, err := grpcClient.New(a.logger, cfg.Client)
	if err != nil {
		a.logger.Fatalf("Failed to create auth client: %s", err)
	}
	a.onShutdown("authClient", func() error { authClient.Close(); return nil })

	tokenValidator := middleware.NewAuthServiceValidator(authClient)

	registration := service.NewRegistration(authClient, store, a.logger, cfg.Compensation)

	a.RESTServer = rest.New(a.logger, store, authClient, registration, tokenValidator, a.health, cfg.REST)

	a.logger.Info("app was built")
	return &a
}

func (a *app) Run(ctx context.Context) error {
	restListener, err := net.Listen("tcp", a.RESTServerAddress)
	if err != nil {
		return fmt.Errorf("listen REST %s: %w", a.RESTServerAddress, err)
	}

	serveErr := make(chan error, 1)

	go func() {
		a.logger.Infof("Starting REST server at address %s...", a.RESTServerAddress)
		if err := a.RESTServer.Listener(restListener); err != nil {
			serveErr <- fmt.Errorf("REST server: %w", err)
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
