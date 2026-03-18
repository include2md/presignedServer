package upload

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"presignedservice/internal/model"
)

type fakeStorage struct {
	url      *url.URL
	statSize int64
	err      error
}

func (f fakeStorage) PresignPutObject(_ context.Context, _, _, _ string, _ time.Duration) (*url.URL, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.url, nil
}

func (f fakeStorage) StatObject(_ context.Context, _, _ string) (int64, error) {
	if f.err != nil {
		return 0, f.err
	}
	return f.statSize, nil
}

type fakeRepo struct {
	file model.UploadedFile
	err  error
}

func (f *fakeRepo) UpsertByObjectKey(_ context.Context, file model.UploadedFile) error {
	if f.err != nil {
		return f.err
	}
	f.file = file
	return nil
}

func (f *fakeRepo) FindByObjectKey(_ context.Context, _ string) (*model.UploadedFile, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &f.file, nil
}

func defaultService(t *testing.T) (*Service, *fakeRepo) {
	t.Helper()
	u, err := url.Parse("http://minio:9000/uploads/key?token=1")
	if err != nil {
		t.Fatal(err)
	}
	repo := &fakeRepo{}
	svc := NewService(Dependencies{
		Bucket:        "uploads",
		Expire:        15 * time.Minute,
		AllowedTypes:  []string{"image/jpeg", "image/png", "application/pdf"},
		Storage:       fakeStorage{url: u, statSize: 123},
		UploadedFiles: repo,
		Now:           func() time.Time { return time.Date(2026, 3, 18, 10, 0, 0, 0, time.UTC) },
	})
	return svc, repo
}

func TestSanitizeFilename(t *testing.T) {
	svc, _ := defaultService(t)
	got := svc.SanitizeFilename("../my avatar?.png")
	if got != "avatar.png" && got != "my_avatar.png" {
		t.Fatalf("unexpected sanitize result: %q", got)
	}
}

func TestCreatePresignedURLValidations(t *testing.T) {
	svc, _ := defaultService(t)
	_, err := svc.CreatePresignedPutURL(context.Background(), PresignInput{UserID: "u1", Filename: "", ContentType: "image/png", Size: 1})
	if err == nil {
		t.Fatal("expected error for empty filename")
	}
	_, err = svc.CreatePresignedPutURL(context.Background(), PresignInput{UserID: "u1", Filename: "a.png", ContentType: "text/plain", Size: 1})
	if err == nil {
		t.Fatal("expected error for non-allowlisted type")
	}
}

func TestCreatePresignedURLGeneratesOwnedKey(t *testing.T) {
	svc, repo := defaultService(t)
	resp, err := svc.CreatePresignedPutURL(context.Background(), PresignInput{
		UserID:      "user-123",
		Filename:    "avatar.png",
		ContentType: "image/png",
		Size:        123,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(resp.ObjectKey, "uploads/user-123/") {
		t.Fatalf("unexpected object key: %s", resp.ObjectKey)
	}
	if repo.file.Status != model.UploadStatusPending {
		t.Fatalf("expected pending status, got %s", repo.file.Status)
	}
}

func TestCompleteUploadChecksOwnership(t *testing.T) {
	svc, _ := defaultService(t)
	err := svc.CompleteUpload(context.Background(), CompleteInput{UserID: "user-1", ObjectKey: "uploads/user-2/x.png"})
	if err == nil {
		t.Fatal("expected ownership error")
	}
}

func TestCompleteUploadChecksObjectExistsAndSize(t *testing.T) {
	u, _ := url.Parse("http://minio:9000/uploads/key?token=1")
	repo := &fakeRepo{}
	svc := NewService(Dependencies{
		Bucket:        "uploads",
		Expire:        15 * time.Minute,
		AllowedTypes:  []string{"image/png"},
		Storage:       fakeStorage{url: u, err: errors.New("not found")},
		UploadedFiles: repo,
		Now:           time.Now,
	})

	err := svc.CompleteUpload(context.Background(), CompleteInput{UserID: "user-1", ObjectKey: "uploads/user-1/x.png"})
	if err == nil {
		t.Fatal("expected stat object error")
	}
}
