package handler

import "net/http"

func (h *Handler) InitRouter() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/parse", h.ParseLog)
	mux.HandleFunc("GET /api/v1/log/{log_id}", h.GetLogInfo)
	mux.HandleFunc("DELETE /api/v1/log/{log_id}", h.DeleteLog)

	mux.HandleFunc("GET /api/v1/topology/{log_id}", h.GetTopology)
	mux.HandleFunc("GET /api/v1/node/{node_id}", h.GetNode)
	mux.HandleFunc("GET /api/v1/port/{node_id}", h.GetPort)

	return mux
}
