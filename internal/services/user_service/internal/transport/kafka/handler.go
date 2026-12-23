// handlers/kafka/handler.go
package kafka_handler

import (
	"context"
	"errors"

	"github.com/alexey-dobry/medical-service/internal/pkg/events"
	pkgkafka "github.com/alexey-dobry/medical-service/internal/pkg/kafka"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository"
)

type Activation interface {
	Activate(ctx context.Context, eventID, userID string) error
	Reject(ctx context.Context, eventID, userID string) error
}

type Handler struct {
	activation Activation
	logger     logger.Logger
}

func New(a Activation, l logger.Logger) *Handler {
	return &Handler{activation: a, logger: l.WithFields("layer", "kafka handler")}
}

func (h *Handler) Handle(ctx context.Context, env events.Envelope) error {
	switch env.Type {
	case events.TypeCredentialsCreated:
		var p events.CredentialsCreated
		if err := env.Decode(&p); err != nil {
			return pkgkafka.Permanent(err)
		}
		return h.mapErr(h.activation.Activate(ctx, env.ID.String(), p.UserID))

	case events.TypeCredentialsRejected:
		var p events.CredentialsRejected
		if err := env.Decode(&p); err != nil {
			return pkgkafka.Permanent(err)
		}
		h.logger.Warnf("registration of %s rejected: %s", p.UserID, p.Reason)
		return h.mapErr(h.activation.Reject(ctx, env.ID.String(), p.UserID))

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
