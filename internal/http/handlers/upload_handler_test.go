package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"presignedservice/internal/http/middleware"
	"presignedservice/internal/service/upload"
)

type fakeUploadService struct {
	presignResp upload.PresignResult
	presignErr  error
	completeErr error
}

func (f fakeUploadService) CreatePresignedPutURL(_ context.Context, _ upload.PresignInput) (upload.PresignResult, error) {
	return f.presignResp, f.presignErr
}

func (f fakeUploadService) CompleteUpload(_ context.Context, _ upload.CompleteInput) error {
	return f.completeErr
}

func TestPresignValidationError(t *testing.T) {
	h := NewUploadHandler(fakeUploadService{})
	body := bytes.NewBufferString(`{"filename":"","contentType":"image/png","size":1}`)
	req := httptest.NewRequest(http.MethodPost, "/api/uploads/presign", body)
	req = req.WithContext(middleware.WithUserID(req.Context(), "user-1"))
	w := httptest.NewRecorder()

	h.HandlePresign(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 got %d", w.Code)
	}
}

func TestPresignSuccess(t *testing.T) {
	h := NewUploadHandler(fakeUploadService{
		presignResp: upload.PresignResult{
			UploadURL: "http://minio/upload",
			ObjectKey: "uploads/user-1/a.png",
			ExpiresAt: time.Date(2026, 3, 18, 0, 0, 0, 0, time.UTC),
		},
	})
	body := bytes.NewBufferString(`{"filename":"a.png","contentType":"image/png","size":1}`)
	req := httptest.NewRequest(http.MethodPost, "/api/uploads/presign", body)
	req = req.WithContext(middleware.WithUserID(req.Context(), "user-1"))
	w := httptest.NewRecorder()

	h.HandlePresign(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["objectKey"] == "" {
		t.Fatal("expected objectKey")
	}
}

func TestCompleteOwnershipError(t *testing.T) {
	h := NewUploadHandler(fakeUploadService{completeErr: errors.New("object key does not belong to user")})
	body := bytes.NewBufferString(`{"objectKey":"uploads/other/file.png"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/uploads/complete", body)
	req = req.WithContext(middleware.WithUserID(req.Context(), "user-1"))
	w := httptest.NewRecorder()

	h.HandleComplete(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 got %d", w.Code)
	}
}
