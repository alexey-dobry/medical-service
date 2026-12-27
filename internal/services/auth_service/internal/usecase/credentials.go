package usecase

import (
	"context"
	"fmt"

	pkg_model "github.com/alexey-dobry/medical-service/internal/pkg/model"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/domain/model"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/repository"
)

const consumerName = "auth_service"

type Credentials struct {
	tx              repository.TxManager
	inboxRepo       repository.InboxRepository
	credentialsRepo repository.Credentials
}

func NewCredentials(
	tx repository.TxManager,
	ir repository.InboxRepository,
	cr repository.Credentials,
) *Credentials {
	return &Credentials{
		tx:              tx,
		inboxRepo:       ir,
		credentialsRepo: cr,
	}
}

type RegisterDTO struct {
	UserID       string `json:"user_id"`
	Email        string `json:"email"`
	PasswordHash string `json:"password"`
	Role         string `json:"role"`
}

func (c *Credentials) Register(ctx context.Context, req RegisterDTO, eventID string) error {
	err := c.tx.Do(ctx, func(ctx context.Context) error {
		fresh, err := c.inboxRepo.Claim(ctx, consumerName, eventID)
		if err != nil || !fresh {
			return fmt.Errorf("claim event: %w", err)
		}

		role, _ := pkg_model.ParseRole(req.Role)

		credentials := model.Credentials{
			UserID:       req.UserID,
			Email:        req.Email,
			PasswordHash: req.PasswordHash,
			Role:         role,
		}

		if err := c.credentialsRepo.Add(ctx, credentials); err != nil {
			return fmt.Errorf("add user credentials: %w", err)
		}

		return nil
	})

	return err
}

func (c *Credentials) Delete(ctx context.Context, userID, eventID string) error {
	err := c.tx.Do(ctx, func(ctx context.Context) error {
		fresh, err := c.inboxRepo.Claim(ctx, consumerName, eventID)
		if err != nil || !fresh {
			return fmt.Errorf("claim event: %w", err)
		}
		if err := c.credentialsRepo.Delete(ctx, userID); err != nil {
			return fmt.Errorf("delete user credentials: %w", err)
		}

		return nil
	})

	return err
}
