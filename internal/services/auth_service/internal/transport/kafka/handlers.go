// handlers/kafka/handler.go
package kafka_handler

import (
	"context"
	"errors"

	"github.com/alexey-dobry/medical-service/internal/pkg/events"
	pkgkafka "github.com/alexey-dobry/medical-service/internal/pkg/kafka"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/repository"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/usecase"
)

type Credentials interface {
	Register(ctx context.Context, req usecase.RegisterDTO, eventID string) error
	Delete(ctx context.Context, eventID, userID string) error
}

type Handler struct {
	credentials Credentials
	logger      logger.Logger
}

func New(c Credentials, l logger.Logger) *Handler {
	return &Handler{credentials: c, logger: l.WithFields("layer", "kafka handler")}
}

func (h *Handler) Handle(ctx context.Context, env events.Envelope) error {
	switch env.Type {
	case events.TypeUserRegistered:
		var p events.UserRegistered
		if err := env.Decode(&p); err != nil {
			return pkgkafka.Permanent(err)
		}

		req := usecase.RegisterDTO{
			UserID:       p.UserID,
			Email:        p.Email,
			PasswordHash: p.PasswordHash,
			Role:         p.Role,
		}

		return h.mapErr(h.credentials.Register(ctx, req, env.ID.String()))

	case events.TypeCredentialsRejected:
		var p events.UserDeleted
		if err := env.Decode(&p); err != nil {
			return pkgkafka.Permanent(err)
		}
		return h.mapErr(h.credentials.Delete(ctx, env.ID.String(), p.UserID))

	default:
		return nil
	}
}

func (h *Handler) mapErr(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return pkgkafka.Permanent(err)
	}
	return err
}
