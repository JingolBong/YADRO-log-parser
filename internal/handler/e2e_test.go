package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecurity_PathTraversal(t *testing.T) {
	h := &Handler{svc: nil}
	router := h.InitRouter()

	payload := []byte(`{"file_path": "../../../../etc/passwd"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/parse", bytes.NewBuffer(payload))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Ожидался статус 400, получен %d", w.Code)
	}

	if !bytes.Contains(w.Body.Bytes(), []byte("path traversal detected")) {
		t.Errorf("Ожидалось сообщение о path traversal, получено: %s", w.Body.String())
	}
}

func TestRouter_NotFound(t *testing.T) {
	h := &Handler{svc: nil}
	router := h.InitRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invalid_path", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Ожидался статус 404, получен %d", w.Code)
	}
}
