package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) GetTopology(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("log_id")
	logID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid log_id", http.StatusBadRequest)
		return
	}

	nodes, err := h.svc.GetNodesByLogID(r.Context(), logID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(nodes)
}

func (h *Handler) GetNode(w http.ResponseWriter, r *http.Request) {
	nodeID := r.PathValue("node_id")

	node, err := h.svc.GetNodeDetails(r.Context(), nodeID)
	if err != nil {
		http.Error(w, "node not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(node)
}

func (h *Handler) GetPort(w http.ResponseWriter, r *http.Request) {
	nodeID := r.PathValue("node_id")

	ports, err := h.svc.GetPortsByNodeID(r.Context(), nodeID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(ports)
}
