package usecase

import (
	"context"
	"fmt"
	"sort"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/domain/model"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository"
)

var allowedUpdateUserFields = map[string]bool{
	"middle_name": true,
	"first_name":  true,
	"last_name":   true,
	"phone":       true,
	"sex":         true,
}

type Profile struct {
	txManager repository.TxManager
	userRepo  repository.UserRepository
}

func NewProfileService(
	tx repository.TxManager,
	ur repository.UserRepository,
) *Profile {
	return &Profile{
		txManager: tx,
		userRepo:  ur,
	}
}

func (p *Profile) Get(ctx context.Context, id string) (model.User, error) {
	patient, err := p.userRepo.GetUser(ctx, id)
	if err != nil {
		return model.User{}, fmt.Errorf("get user: %w", err)
	}

	return patient, nil
}

// type DoctorCard struct {
// }

// func (p *Profile) GetDoctorCard(ctx context.Context, id string) (DoctorCard, error) {
// 	doctor, err := p.userRepo.GetUser(ctx, id)
// 	if err != nil {
// 		return DoctorCard{}, fmt.Errorf("get user: %w", err)
// 	}

// 	doctorAdditionalData, err := p.userRepo.GetDoctorData(ctx, id)
// 	if err != nil {
// 		return DoctorCard{}, fmt.Errorf("get doctor data: %w", err)
// 	}

// 	doctorCard := DoctorCard{

// 	}

// 	return DoctorCard{}, nil
// }

func (p *Profile) Update(ctx context.Context, userID string, updateData map[string]interface{}) error {
	if len(updateData) == 0 {
		return nil
	}

	keys := make([]string, 0, len(updateData))
	for k := range updateData {
		if !allowedUpdateUserFields[k] {
			return fmt.Errorf("%w: %q", repository.ErrInvalidField, k)
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	setClauses := make([]string, 0, len(keys))
	args := make([]any, 0, len(keys)+1)

	for i, key := range keys {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", key, i+1))
		args = append(args, updateData[key])
	}

	args = append(args, userID)

	if err := p.userRepo.UpdateUser(ctx, userID, updateData); err != nil {
		return fmt.Errorf("update: %w", err)
	}

	return nil
}
