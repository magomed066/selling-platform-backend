package roles

import (
	"context"
)

type Handler struct {
	service service
}

func NewHandler(service service) Handler {
	return Handler{
		service: service,
	}
}

func (h *Handler) FindByName(ctx context.Context, name string) (Role, error) {
	return h.service.GetByName(ctx, name)
}
