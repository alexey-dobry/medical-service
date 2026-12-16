package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/domain/model"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository"
)

type DoctorDirectory struct {
	txManager  repository.TxManager
	userRepo   repository.UserRepository
	searchRepo repository.SearchRepository
}

func NewDoctorDirectory(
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

type SearchParams struct {
	FirstName  string
	MiddleName string
	LastName   string
	Sex        string
	Specialty  string
	Services   []string
}

type preview struct {
	ID             string
	Name           string
	Surname        string
	Patronymic     string
	Specialty      string
	WorkExperience int
}

func (d *DoctorDirectory) Search(ctx context.Context, req SearchParams) ([]preview, error) {
	params := model.DoctorSearchParams{
		FirstName:  req.FirstName,
		MiddleName: req.MiddleName,
		LastName:   req.LastName,
		Sex:        req.Sex,
		Specialty:  req.Specialty,
		Services:   req.Services,
	}

	doctorIDs, err := d.searchRepo.SearchDoctor(ctx, params)
	if err != nil {
		return []preview{}, fmt.Errorf("doctors search: %w", err)
	}

	doctors := make([]preview, 0, len(doctorIDs))
	for _, id := range doctorIDs {
		user, err := d.userRepo.GetUser(ctx, id)
		if errors.Is(err, repository.ErrNotFound) {
			// Поисковый индекс догоняет Postgres с задержкой.
			continue
		} else if err != nil {
			return []preview{}, fmt.Errorf("get user: %w", err)
		}

		doctorData, err := d.userRepo.GetDoctor(ctx, id)
		if err != nil {
			return []preview{}, fmt.Errorf("get doctor data: %w", err)
		}

		doctors = append(doctors, preview{
			Name:           user.FirstName,
			Surname:        user.LastName,
			Patronymic:     user.MiddleName,
			Specialty:      doctorData.Specialty,
			WorkExperience: doctorData.WorkExperience,
			ID:             id,
		})
	}

	return doctors, nil
}

type card struct {
	Name           string
	Surname        string
	Patronymic     string
	Specialty      string
	WorkExperience int
	Description    string
	Services       []string
}

func (d *DoctorDirectory) GetCard(ctx context.Context, id string) (card, error) {
	user, err := d.userRepo.GetUser(ctx, id)
	if err != nil {
		return card{}, fmt.Errorf("get user: %w", err)
	}

	doctorData, err := d.userRepo.GetDoctor(ctx, id)
	if err != nil {
		return card{}, fmt.Errorf("get doctor data: %w", err)
	}

	card := card{
		Name:           user.FirstName,
		Surname:        user.LastName,
		Patronymic:     user.MiddleName,
		Specialty:      doctorData.Specialty,
		WorkExperience: doctorData.WorkExperience,
		Description:    doctorData.Description,
		Services:       doctorData.Services,
	}

	return card, nil
}
