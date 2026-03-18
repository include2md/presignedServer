package router

import (
	"net/http"

	"presignedservice/internal/http/handlers"
	"presignedservice/internal/http/middleware"
)

type Dependencies struct {
	UploadHandler *handlers.UploadHandler
	UseFakeJWT    bool
}

func New(dep Dependencies) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	if dep.UploadHandler != nil {
		presign := http.HandlerFunc(dep.UploadHandler.HandlePresign)
		complete := http.HandlerFunc(dep.UploadHandler.HandleComplete)
		if dep.UseFakeJWT {
			presign = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				middleware.RequireFakeJWT(http.HandlerFunc(dep.UploadHandler.HandlePresign)).ServeHTTP(w, r)
			})
			complete = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				middleware.RequireFakeJWT(http.HandlerFunc(dep.UploadHandler.HandleComplete)).ServeHTTP(w, r)
			})
		}
		mux.Handle("POST /api/uploads/presign", presign)
		mux.Handle("POST /api/uploads/complete", complete)
	}

	return middleware.AllowCORS(mux)
}
