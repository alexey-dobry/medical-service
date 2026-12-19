package usecase

import (
	"context"
	"errors"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/domain/model"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository"
)

const consumerName = "user_service"

type Activation struct {
	tx     repository.TxManager
	inbox  repository.InboxRepository
	users  repository.UserRepository
	search repository.SearchRepository
}

func NewActivation(tx repository.TxManager, ib repository.InboxRepository,
	ur repository.UserRepository, sr repository.SearchRepository) *Activation {
	return &Activation{tx: tx, inbox: ib, users: ur, search: sr}
}

func (a *Activation) Activate(ctx context.Context, eventID, userID string) error {
	err := a.tx.Do(ctx, func(ctx context.Context) error {
		fresh, err := a.inbox.Claim(ctx, consumerName, eventID)
		if err != nil || !fresh {
			return err
		}
		return a.users.SetState(ctx, userID, model.StatusPending, model.StatusActive)
	})
	if err != nil {
		return err
	}

	// Индексация вне транзакции и при каждой доставке, даже повторной:
	// если в прошлый раз упал ES, inbox уже отметил событие, и иначе врач не попадёт в поиск.
	// Запись в ES по id идемпотентна, повтор безопасен.
	return a.indexIfDoctor(ctx, userID)
}

func (a *Activation) Reject(ctx context.Context, eventID string, userID string) error {
	return a.tx.Do(ctx, func(ctx context.Context) error {
		fresh, err := a.inbox.Claim(ctx, consumerName, eventID)
		if err != nil || !fresh {
			return err
		}
		return a.users.SetState(ctx, userID, model.StatusPending, model.StatusFailed)
	})
}

func (a *Activation) indexIfDoctor(ctx context.Context, userID string) error {
	doctor, err := a.users.GetDoctor(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	user, err := a.users.GetUser(ctx, userID)
	if err != nil {
		return err
	}

	params := model.DoctorSearchParams{
		ID:         userID,
		FirstName:  user.FirstName,
		MiddleName: user.MiddleName,
		LastName:   user.LastName,
		Sex:        user.Sex,
		Specialty:  doctor.Specialty,
		Services:   doctor.Services,
	}

	return a.search.AddDoctor(ctx, params)
}
