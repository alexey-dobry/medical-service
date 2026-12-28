package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/events"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/domain/model"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/domain/utils"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository"
	"github.com/google/uuid"
)

var (
	ErrAlreadyExists = errors.New("user already exists")
	ErrValidation    = errors.New("validation failed")
	ErrInvalidPhoto  = errors.New("invalid photo")
)

// Registration создаёт аккаунты для всей системы
type Registration struct {
	txManager  repository.TxManager
	userRepo   repository.UserRepository
	metaRepo   repository.MetaRepository
	searchRepo repository.SearchRepository
}

func NewRegistrationService(
	tx repository.TxManager,
	ur repository.UserRepository,
	mr repository.MetaRepository,
	sr repository.SearchRepository,
) *Registration {
	return &Registration{
		txManager:  tx,
		userRepo:   ur,
		metaRepo:   mr,
		searchRepo: sr,
	}
}

// PatientRegistration — запрос регистрации пациента.
type PatientRegistration struct {
	FirstName  string
	MiddleName string
	LastName   string
	Phone      string
	Email      string
	Sex        string
	BirthDate  time.Time

	Password string

	Photo *TempPhoto
}

// RegisterPatient создаёт учётные данные и профиль, возвращает пару токенов от auth_service.
func (r *Registration) RegisterPatient(ctx context.Context, req PatientRegistration) error {
	userID := uuid.NewString()

	photoID := uuid.NewString()

	var photo *model.Photo
	if req.Photo != nil {
		photo = &model.Photo{
			ID:         photoID,
			Name:       req.Photo.Name,
			MimeType:   req.Photo.MimeType,
			Size:       req.Photo.Size,
			UserID:     userID,
			StorageKey: req.Photo.StorageKey,
		}

		if err := photo.Validate(); err != nil {
			return fmt.Errorf("%w: photo: %w", ErrValidation, err)
		}
	}

	user := model.User{
		ID:         userID,
		FirstName:  req.FirstName,
		MiddleName: req.MiddleName,
		LastName:   req.LastName,
		Email:      req.Email,
		Phone:      req.Phone,
		Sex:        req.Sex,
		BirthDate:  req.BirthDate,
	}

	if err := user.Validate(); err != nil {
		return ErrValidation
	}

	passwordHash, _ := utils.HashPassword(req.Password)

	payload := events.UserRegistered{
		UserID:       userID,
		Email:        req.Email,
		PasswordHash: passwordHash,
		Role:         "patient",
	}

	envelope, err := events.New(events.TypeUserRegistered, events.SourceUser, userID, payload)
	if err != nil {
		return fmt.Errorf("envelope create: %w", err)
	}

	marshalledEnvelope, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("envelope marshal: %w", err)
	}

	err = r.txManager.Do(ctx, func(ctx context.Context) error {
		if err := r.userRepo.AddPatient(ctx, user, json.RawMessage(marshalledEnvelope)); err != nil {
			return fmt.Errorf("add patient: %w", err)
		}

		if photo != nil {
			if err := r.metaRepo.Create(ctx, *photo); err != nil {
				return fmt.Errorf("meta - Create(): %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

// DoctorRegistration — провалидированный запрос админа на добавление врача.
type DoctorRegistration struct {
	FirstName  string
	MiddleName string
	LastName   string
	Phone      string
	Email      string
	Sex        string
	BirthDate  time.Time

	Specialty      string
	WorkExperience int
	Description    string
	Services       []string

	Password string

	Photo *TempPhoto
}

type User struct {
}

func (r *Registration) RegisterDoctor(ctx context.Context, req DoctorRegistration) error {
	if req.Photo == nil {
		return fmt.Errorf("%w: photo is required for a doctor", ErrInvalidPhoto)
	}

	userID := uuid.NewString()

	photoID := uuid.NewString()

	photo := &model.Photo{
		ID:         photoID,
		Name:       req.Photo.Name,
		MimeType:   req.Photo.MimeType,
		Size:       req.Photo.Size,
		UserID:     userID,
		StorageKey: req.Photo.StorageKey,
	}

	if err := photo.Validate(); err != nil {
		return fmt.Errorf("%w: photo: %w", ErrValidation, err)
	}

	user := model.User{
		ID:         userID,
		FirstName:  req.FirstName,
		MiddleName: req.MiddleName,
		LastName:   req.LastName,
		Email:      req.Email,
		Phone:      req.Phone,
		Sex:        req.Sex,
		BirthDate:  req.BirthDate,
	}

	if err := user.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrValidation, err)
	}

	doctor := model.DoctorAdditionalData{
		UserID:         userID,
		Specialty:      req.Specialty,
		WorkExperience: req.WorkExperience,
		Description:    req.Description,
		Services:       req.Services,
	}

	if err := doctor.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrValidation, err)
	}

	passwordHash, _ := utils.HashPassword(req.Password)

	payload := events.UserRegistered{
		UserID:       userID,
		Email:        req.Email,
		PasswordHash: passwordHash,
		Role:         "doctor",
	}

	envelope, err := events.New(events.TypeUserRegistered, events.SourceUser, userID, payload)
	if err != nil {
		return fmt.Errorf("envelope: %w", err)
	}

	marshalledEnvelope, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("envelope marshal: %w", err)
	}

	err = r.txManager.Do(ctx, func(ctx context.Context) error {
		if err := r.userRepo.AddDoctor(ctx, user, doctor, json.RawMessage(marshalledEnvelope)); err != nil {
			return fmt.Errorf("add doctor: %w", err)
		}

		if err := r.metaRepo.Create(ctx, *photo); err != nil {
			return fmt.Errorf("meta - Create(): %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	if err := r.searchRepo.AddDoctor(ctx, model.DoctorSearchParams{
		ID:         userID,
		FirstName:  req.FirstName,
		MiddleName: req.MiddleName,
		LastName:   req.LastName,
		Sex:        req.Sex,
		Specialty:  req.Specialty,
		Services:   req.Services,
	}); err != nil {
		return fmt.Errorf("doctor index: %w", err)
	}

	return nil
}
