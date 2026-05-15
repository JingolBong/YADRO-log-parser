package handler

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

type parseRequest struct {
	FilePath string `json:"file_path"`
}

func (h *Handler) ParseLog(w http.ResponseWriter, r *http.Request) {
	var req parseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	cleanPath := filepath.Clean(req.FilePath)
	if strings.Contains(cleanPath, "..") {
		http.Error(w, "invalid file path: path traversal detected", http.StatusBadRequest)
		return
	}

	logID, err := h.svc.ProcessLog(r.Context(), req.FilePath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(map[string]int{"log_id": logID})
}

func (h *Handler) GetLogInfo(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("log_id")
	logID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid log_id", http.StatusBadRequest)
		return
	}

	log, err := h.svc.GetLogByID(r.Context(), logID)
	if err != nil {
		http.Error(w, "log not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(log)
}

func (h *Handler) DeleteLog(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("log_id")
	logID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid log_id", http.StatusBadRequest)
		return
	}

	if err := h.svc.DeleteLog(r.Context(), logID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
