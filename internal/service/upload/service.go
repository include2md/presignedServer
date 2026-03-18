package upload

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"presignedservice/internal/model"
	"presignedservice/internal/repository"
)

type Storage interface {
	PresignPutObject(ctx context.Context, bucket, objectKey, contentType string, expire time.Duration) (*url.URL, error)
	StatObject(ctx context.Context, bucket, objectKey string) (int64, error)
}

type Dependencies struct {
	Bucket        string
	Expire        time.Duration
	AllowedTypes  []string
	Storage       Storage
	UploadedFiles repository.UploadedFileRepository
	Now           func() time.Time
}

type Service struct {
	bucket        string
	expire        time.Duration
	allowedTypes  map[string]struct{}
	storage       Storage
	uploadedFiles repository.UploadedFileRepository
	now           func() time.Time
}

type PresignInput struct {
	UserID      string
	Filename    string
	ContentType string
	Size        int64
}

type PresignResult struct {
	UploadURL string
	ObjectKey string
	ExpiresAt time.Time
}

type CompleteInput struct {
	UserID    string
	ObjectKey string
}

func NewService(dep Dependencies) *Service {
	allowed := make(map[string]struct{}, len(dep.AllowedTypes))
	for _, t := range dep.AllowedTypes {
		allowed[t] = struct{}{}
	}
	now := dep.Now
	if now == nil {
		now = time.Now
	}
	return &Service{
		bucket:        dep.Bucket,
		expire:        dep.Expire,
		allowedTypes:  allowed,
		storage:       dep.Storage,
		uploadedFiles: dep.UploadedFiles,
		now:           now,
	}
}

func (s *Service) CreatePresignedPutURL(ctx context.Context, in PresignInput) (PresignResult, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return PresignResult{}, fmt.Errorf("user id is required")
	}
	if strings.TrimSpace(in.Filename) == "" {
		return PresignResult{}, fmt.Errorf("filename is required")
	}
	if in.Size <= 0 {
		return PresignResult{}, fmt.Errorf("size must be greater than 0")
	}
	//if _, ok := s.allowedTypes[in.ContentType]; !ok {
	//	return PresignResult{}, fmt.Errorf("content type not allowed")
	//}

	safeFilename := s.SanitizeFilename(in.Filename)
	objectKey := fmt.Sprintf("uploads/%s/%s-%s", in.UserID, uuid.NewString(), safeFilename)

	presignedURL, err := s.storage.PresignPutObject(ctx, s.bucket, objectKey, in.ContentType, s.expire)
	if err != nil {
		return PresignResult{}, fmt.Errorf("create presigned url: %w", err)
	}

	now := s.now().UTC()
	if err := s.uploadedFiles.UpsertByObjectKey(ctx, model.UploadedFile{
		UserID:           in.UserID,
		Bucket:           s.bucket,
		ObjectKey:        objectKey,
		OriginalFilename: safeFilename,
		ContentType:      in.ContentType,
		Size:             in.Size,
		Status:           model.UploadStatusPending,
		CreatedAt:        now,
		UpdatedAt:        now,
	}); err != nil {
		return PresignResult{}, fmt.Errorf("save pending upload: %w", err)
	}

	return PresignResult{
		UploadURL: presignedURL.String(),
		ObjectKey: objectKey,
		ExpiresAt: now.Add(s.expire),
	}, nil
}

func (s *Service) CompleteUpload(ctx context.Context, in CompleteInput) error {
	if strings.TrimSpace(in.ObjectKey) == "" {
		return fmt.Errorf("object key is required")
	}
	prefix := fmt.Sprintf("uploads/%s/", in.UserID)
	if !strings.HasPrefix(in.ObjectKey, prefix) {
		return fmt.Errorf("object key does not belong to user")
	}

	size, err := s.storage.StatObject(ctx, s.bucket, in.ObjectKey)
	if err != nil {
		return fmt.Errorf("object not found")
	}
	if size <= 0 {
		return fmt.Errorf("uploaded object is empty")
	}

	now := s.now().UTC()
	return s.uploadedFiles.UpsertByObjectKey(ctx, model.UploadedFile{
		UserID:    in.UserID,
		Bucket:    s.bucket,
		ObjectKey: in.ObjectKey,
		Size:      size,
		Status:    model.UploadStatusUploaded,
		UpdatedAt: now,
		CreatedAt: now,
	})
}

var unsafeCharsRegex = regexp.MustCompile(`[^a-zA-Z0-9._-]`)

func (s *Service) SanitizeFilename(filename string) string {
	base := filepath.Base(strings.TrimSpace(filename))
	base = strings.ReplaceAll(base, " ", "_")
	base = unsafeCharsRegex.ReplaceAllString(base, "")
	if base == "" {
		return "file"
	}
	return base
}
