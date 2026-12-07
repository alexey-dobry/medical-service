package repository

//go:generate mockgen -source=repository.go -destination=mocks/repository_mock.go -package=mocks
import (
	"context"
	"encoding/json"
	"io"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/domain/model"
	"github.com/google/uuid"
)

type UserRepository interface {
	AddPatient(ctx context.Context, userData model.User, envelope json.RawMessage) error

	GetPatient(ctx context.Context, ID uuid.UUID) (model.User, error)

	AddDoctor(ctx context.Context, userData model.User, doctorData model.DoctorAdditionalData, envelope json.RawMessage) error

	GetDoctor(ctx context.Context, ID uuid.UUID) (model.User, model.DoctorAdditionalData, error)

	DeleteUser(ctx context.Context, ID uuid.UUID) error

	UpdateUser(ctx context.Context, ID uuid.UUID, data map[string]interface{}) error
}

type MetaRepository interface {
	Create(ctx context.Context, photo model.Photo) error

	GetByID(ctx context.Context, ID uuid.UUID) (model.Photo, error)

	DeleteByUserID(ctx context.Context, userID uuid.UUID) (string, error)
}

type SearchRepository interface {
	AddDoctor(ctx context.Context, doctorData model.DoctorSearchParams) error

	SearchDoctor(ctx context.Context, searchParams model.DoctorSearchParams) ([]uuid.UUID, error)

	DeleteDoctor(ctx context.Context, ID uuid.UUID) error
}

type PhotosRepository interface {
	Put(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error

	Get(ctx context.Context, key string) (string, error)

	Delete(ctx context.Context, key string) error

	Stat(ctx context.Context, key string) (model.StorageObjectInfo, error)

	Copy(ctx context.Context, key, src, dst string) error
}
