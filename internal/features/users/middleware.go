package users

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	mainErrors "selling-app/internal/shared/errors/main"
	usersErrors "selling-app/internal/shared/errors/users"
	"selling-app/internal/shared/utils"
)

const (
	userContextKey = "user"
)

func (h *Handler) UserContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := utils.GetAndVerifyToken(r)
		if err != nil {
			mainErrors.UnauthorizedErrorResponse(w, r, err)
			return
		}

		user, err := h.service.GetByID(r.Context(), userID)
		if err != nil {
			if errors.Is(err, usersErrors.UserNotFound) {
				mainErrors.NotFoundResponse(w, r, err)
				return
			}

			mainErrors.InternalServerError(w, r, err)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, &user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetUserFromContext(ctx context.Context) (*User, error) {
	user, ok := ctx.Value(userContextKey).(*User)
	if !ok {
		return &User{}, fmt.Errorf("unauthorized")
	}
	return user, nil
}
