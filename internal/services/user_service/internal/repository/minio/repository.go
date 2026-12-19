package minio

import (
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
	"github.com/minio/minio-go/v7"
)

type Repository struct {
	db *minio.Client
	// presigner подписывает URL для публичного эндпоинта
	presigner *minio.Client
	bucket    string
	urlExpiry time.Duration
	logger    logger.Logger
}

func NewPhotoRepository(db, presigner *minio.Client, logger logger.Logger, bucket string, urlExpiry time.Duration) *Repository {
	return &Repository{
		db:        db,
		presigner: presigner,
		bucket:    bucket,
		urlExpiry: urlExpiry,
		logger:    logger,
	}
}
