package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"presignedservice/internal/apperror"
	"presignedservice/internal/http/middleware"
	"presignedservice/internal/service/upload"
)

type UploadService interface {
	CreatePresignedPutURL(ctx context.Context, in upload.PresignInput) (upload.PresignResult, error)
	CompleteUpload(ctx context.Context, in upload.CompleteInput) error
}

type UploadHandler struct {
	uploadSvc UploadService
}

type PresignRequest struct {
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}

type PresignResponse struct {
	UploadURL string `json:"uploadUrl"`
	ObjectKey string `json:"objectKey"`
	ExpiresAt string `json:"expiresAt"`
}

type CompleteRequest struct {
	ObjectKey string `json:"objectKey"`
}

func NewUploadHandler(svc UploadService) *UploadHandler {
	return &UploadHandler{uploadSvc: svc}
}

func (h *UploadHandler) HandlePresign(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		apperror.WriteJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req PresignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.WriteJSONError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if strings.TrimSpace(req.Filename) == "" || req.Size <= 0 || strings.TrimSpace(req.ContentType) == "" {
		apperror.WriteJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.uploadSvc.CreatePresignedPutURL(r.Context(), upload.PresignInput{
		UserID:      userID,
		Filename:    req.Filename,
		ContentType: req.ContentType,
		Size:        req.Size,
	})
	if err != nil {
		apperror.WriteJSONError(w, mapServiceErrToHTTP(err), err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(PresignResponse{
		UploadURL: resp.UploadURL,
		ObjectKey: resp.ObjectKey,
		ExpiresAt: resp.ExpiresAt.UTC().Format("2006-01-02T15:04:05Z"),
	})
}

func (h *UploadHandler) HandleComplete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		apperror.WriteJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CompleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.WriteJSONError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if strings.TrimSpace(req.ObjectKey) == "" {
		apperror.WriteJSONError(w, http.StatusBadRequest, "objectKey is required")
		return
	}

	if err := h.uploadSvc.CompleteUpload(r.Context(), upload.CompleteInput{UserID: userID, ObjectKey: req.ObjectKey}); err != nil {
		apperror.WriteJSONError(w, mapServiceErrToHTTP(err), err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func mapServiceErrToHTTP(err error) int {
	if err == nil {
		return http.StatusInternalServerError
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "required"), strings.Contains(msg, "not allowed"), strings.Contains(msg, "does not belong"):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
