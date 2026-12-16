package usecase

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/alexey-dobry/medical-service/internal/pkg/events"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository"
)

type DoctorAdmin struct {
	txManager  repository.TxManager
	userRepo   repository.UserRepository
	searchRepo repository.SearchRepository
}

func NewDoctorAdmin(
	tx repository.TxManager,
	ur repository.UserRepository,
	sr repository.SearchRepository,
) *DoctorDirectory {
	return &DoctorDirectory{
		txManager:  tx,
		userRepo:   ur,
		searchRepo: sr,
	}
}

func (d *DoctorAdmin) Delete(ctx context.Context, id string) error {
	payload := events.UserDeleted{
		UserID: id,
	}

	envelope, err := events.New(events.TypeUserRegistered, events.SourceUser, id, payload)
	if err != nil {
		return fmt.Errorf("envelope: %w", err)
	}

	marshalledEnvelope, err := json.Marshal(envelope)
	if err != nil {
		fmt.Errorf("envelope marshal: %w", err)
	}

	if err := d.searchRepo.DeleteDoctor(ctx, id); err != nil {
		return fmt.Errorf("delete search entry: %w", err)
	}

	if err := d.userRepo.DeleteUser(ctx, id, json.RawMessage(marshalledEnvelope)); err != nil {
		return fmt.Errorf("delete user data: %w", err)
	}

	return nil
}
