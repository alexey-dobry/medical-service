package minio

import (
	"context"
	"fmt"
	"io"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/domain/model"
	"github.com/minio/minio-go/v7"
)

func (r *Repository) Put(
	ctx context.Context,
	key string,
	reader io.Reader,
	size int64,
	contentType string,
) error {
	opts := minio.PutObjectOptions{
		ContentType: contentType,
	}

	_, err := r.db.PutObject(
		ctx,
		r.bucket,
		key,
		reader,
		size,
		opts,
	)

	return err
}

func (r *Repository) Get(ctx context.Context, key string) (string, error) {
	_, err := r.db.StatObject(
		ctx,
		r.bucket,
		key,
		minio.StatObjectOptions{},
	)
	if err != nil {
		return "", err
	}

	presignedURL, err := r.presigner.PresignedGetObject(
		context.Background(),
		r.bucket,
		key,
		r.urlExpiry,
		nil,
	)
	if err != nil {
		return "", err
	}

	return presignedURL.String(), nil
}

func (r *Repository) Delete(ctx context.Context, key string) error {
	return r.db.RemoveObject(
		ctx,
		r.bucket,
		key,
		minio.RemoveObjectOptions{},
	)
}

func (r *Repository) Stat(ctx context.Context, key string) (model.StorageObjectInfo, error) {
	info, err := r.db.StatObject(
		ctx,
		r.bucket,
		key,
		minio.StatObjectOptions{},
	)
	if err != nil {
		return model.StorageObjectInfo{}, err
	}

	return model.StorageObjectInfo{
		Size:         info.Size,
		ContentType:  info.ContentType,
		LastModified: info.LastModified,
	}, nil
}

func (r *Repository) Move(ctx context.Context, src, dst string) error {
	_, err := r.db.CopyObject(ctx,
		minio.CopyDestOptions{Bucket: r.bucket, Object: dst},
		minio.CopySrcOptions{Bucket: r.bucket, Object: src},
	)
	if err != nil {
		return fmt.Errorf("copy object: %w", err)
	}

	if err := r.db.RemoveObject(ctx, r.bucket, src, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("remove object: %w", err)
	}

	return nil
}
