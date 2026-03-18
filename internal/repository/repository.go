package repository

import (
	"context"
	"presignedservice/internal/model"
)

type UploadedFileRepository interface {
	UpsertByObjectKey(ctx context.Context, file model.UploadedFile) error
	FindByObjectKey(ctx context.Context, objectKey string) (*model.UploadedFile, error)
}
