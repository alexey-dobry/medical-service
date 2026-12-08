package model

import (
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/validator"
)

type Photo struct {
	ID       string `validate:"required,uuid"`
	Name     string `validate:"required,max=255,excludesall=/\\"`
	MimeType string `validate:"required,oneof=image/jpeg image/png image/webp"`
	Size     int64  `validate:"gt=0,lte=5242880"`
	UserID   string `validate:"required,uuid"`

	StorageKey string `validate:"required"`
}

func (p *Photo) Validate() error {
	return validator.V.Struct(p)
}

type StorageObjectInfo struct {
	Size         int64
	ContentType  string
	LastModified time.Time
}
