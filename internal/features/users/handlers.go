package users

import (
	"errors"
	"net/http"
	"selling-app/internal/auth"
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

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var body userDTO.LoginUserPayload

	if err := request.ReadJson(w, r, &body); err != nil {
		mainErrors.BadRequestResponse(w, r, err)
		return
	}

	if err := request.Validate.Struct(body); err != nil {
		mainErrors.BadRequestResponse(w, r, err)
		return
	}

	user, err := h.service.Login(r.Context(), body)
	if err != nil {
		if errors.Is(err, usersErrors.UserNotFound) {
			mainErrors.UnauthorizedErrorResponse(
				w, r, usersErrors.ErrInvalidCredentials,
			)
			return
		}

		mainErrors.InternalServerError(w, r, err)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password))
	if err != nil {
		mainErrors.UnauthorizedErrorResponse(
			w, r, usersErrors.ErrInvalidCredentials,
		)
		return
	}

	token, err := auth.GenerateAuthToken(user.ID)
	if err != nil {
		mainErrors.InternalServerError(w, r, err)
		return
	}

	loggedInUser := UserWithAuthToken{
		User:        user,
		AccessToken: token,
	}

	if err := request.WriteResponse(w, http.StatusOK, loggedInUser); err != nil {
		mainErrors.InternalServerError(w, r, err)
		return
	}
}

func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	user, err := GetUserFromContext(r.Context())
	if err != nil {
		mainErrors.InternalServerError(w, r, err)
		return
	}

	if err := request.WriteResponse(w, http.StatusOK, user); err != nil {
		mainErrors.InternalServerError(w, r, err)
		return
	}
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.GetAll(r.Context())
	if err != nil {
		mainErrors.InternalServerError(w, r, err)
		return
	}

	if err := request.WriteResponse(w, http.StatusOK, users); err != nil {
		mainErrors.InternalServerError(w, r, err)
		return
	}
}
