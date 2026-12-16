package usecase

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository"
	"github.com/google/uuid"
)

// MaxPhotoSize — максимальный размер фото профиля.
const MaxPhotoSize = 5 << 20 // 5 MiB

type Photo struct {
	photoRepo repository.PhotosRepository
	metaRepo  repository.MetaRepository
}

func NewPhotoService(
	pr repository.PhotosRepository,
	mr repository.MetaRepository,
) *Photo {
	return &Photo{
		photoRepo: pr,
		metaRepo:  mr,
	}
}

// PhotoUpload — фото профиля, полученное от клиента.
type PhotoUpload struct {
	Name     string
	MimeType string
	Size     int64
	Content  io.Reader
}

type TempPhoto struct {
	Name       string
	MimeType   string
	Size       int64
	Content    io.Reader
	StorageKey string
}

func (p *PhotoUpload) Validate() error {
	if !strings.HasPrefix(p.MimeType, "image/") {
		return fmt.Errorf("%w: unsupported content type %q", ErrInvalidPhoto, p.MimeType)
	}
	if p.Size <= 0 || p.Size > MaxPhotoSize {
		return fmt.Errorf("%w: size must be between 1 byte and %d bytes", ErrInvalidPhoto, MaxPhotoSize)
	}
	return nil
}

func (p *Photo) Upload(ctx context.Context, req *PhotoUpload) (TempPhoto, error) {
	if err := req.Validate(); err != nil {
		return TempPhoto{}, ErrInvalidPhoto
	}

	tmpKey := "tmp/" + uuid.NewString()

	err := p.photoRepo.Put(
		ctx,
		tmpKey,
		req.Content,
		req.Size,
		req.MimeType,
	)
	if err != nil {
		return TempPhoto{}, fmt.Errorf("put: %w", err)
	}

	return TempPhoto{
		Name:       req.Name,
		MimeType:   req.MimeType,
		Size:       req.Size,
		Content:    req.Content,
		StorageKey: tmpKey,
	}, nil
}

func (p *Photo) GetPresignedURL(ctx context.Context, userID string) (string, error) {
	meta, err := p.metaRepo.GetByUserID(ctx, userID)
	if err != nil {
		return "", err
	}

	url, err := p.photoRepo.Get(ctx, meta.StorageKey)
	if err != nil {
		return "", err
	}

	return url, nil
}

func (p *Photo) Remove(ctx context.Context, userID string) error {
	meta, err := p.metaRepo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	if err := p.photoRepo.Delete(ctx, meta.StorageKey); err != nil {
		return fmt.Errorf("remove orphaned photo %s: %w", meta.StorageKey, err)
	}

	return nil
}
