package repository

//go:generate mockgen -source=repository.go -destination=mocks/repository_mock.go -package=mocks
import (
	"context"
	"encoding/json"
	"io"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/domain/model"
)

type InboxRepository interface {
	Claim(ctx context.Context, consumer string, eventID string) (bool, error)
}

type UserRepository interface {
	AddPatient(ctx context.Context, userData model.User, envelope json.RawMessage) error

	AddDoctor(ctx context.Context, userData model.User, doctorData model.DoctorAdditionalData, envelope json.RawMessage) error

	GetUser(ctx context.Context, id string) (model.User, error)

	GetDoctor(ctx context.Context, id string) (model.DoctorAdditionalData, error)

	DeleteUser(ctx context.Context, id string, envelope json.RawMessage) error

	UpdateUser(ctx context.Context, id string, data map[string]interface{}) error

	SetState(ctx context.Context, id string, from, to model.Status) error
}

type MetaRepository interface {
	Create(ctx context.Context, photo model.Photo) error

	GetByID(ctx context.Context, id string) (model.Photo, error)

	GetByUserID(ctx context.Context, userId string) (model.Photo, error)

	DeleteByUserID(ctx context.Context, userID string) (string, error)
}

type SearchRepository interface {
	AddDoctor(ctx context.Context, doctorData model.DoctorSearchParams) error

	SearchDoctor(ctx context.Context, searchParams model.DoctorSearchParams) ([]string, error)

	DeleteDoctor(ctx context.Context, id string) error
}

type PhotosRepository interface {
	Put(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error

	Get(ctx context.Context, key string) (string, error)

	Delete(ctx context.Context, key string) error

	Stat(ctx context.Context, key string) (model.StorageObjectInfo, error)

	Move(ctx context.Context, key, src, dst string) error
}
