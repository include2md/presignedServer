package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAllowCORSPreflight(t *testing.T) {
	h := AllowCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodOptions, "/api/uploads/presign", nil)
	req.Header.Set("Origin", "null")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Fatal("missing allow origin")
	}
}

func TestAllowCORSNonPreflight(t *testing.T) {
	called := false
	h := AllowCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/uploads/presign", nil)
	req.Header.Set("Origin", "null")
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if !called {
		t.Fatal("expected wrapped handler to be called")
	}
	if w.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Fatal("missing allow origin")
	}
}
