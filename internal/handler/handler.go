package handler

import "github.com/JingolBong/testTask/internal/service"

type Handler struct {
	svc *service.LogService
}

func NewHandler(svc *service.LogService) *Handler {
	return &Handler{svc: svc}
}
