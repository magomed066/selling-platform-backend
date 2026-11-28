package users

import (
	"errors"
	"net/http"
	userDTO "selling-app/internal/features/users/dto"
	mainErrors "selling-app/internal/shared/errors/main"
	usersErrors "selling-app/internal/shared/errors/users"
	"selling-app/internal/shared/request"

	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	service service
}

func NewHandler(service service) Handler {
	return Handler{
		service: service,
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var body userDTO.RegisterUserPayload

	if err := request.ReadJson(w, r, &body); err != nil {
		mainErrors.BadRequestResponse(w, r, err)
		return
	}

	if err := request.Validate.Struct(body); err != nil {
		mainErrors.BadRequestResponse(w, r, err)
		return
	}

	user, err := h.service.CreateUser(r.Context(), body)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			mainErrors.BadRequestResponse(w, r, usersErrors.ErrPasswordTooLong)
			return
		}

		if err == usersErrors.ErrDuplicateEmail {
			mainErrors.BadRequestResponse(w, r, usersErrors.ErrDuplicateEmail)
			return
		}

		mainErrors.InternalServerError(w, r, err)
		return
	}

	if err := request.WriteResponse(w, http.StatusCreated, user); err != nil {
		mainErrors.InternalServerError(w, r, err)
		return
	}
}
