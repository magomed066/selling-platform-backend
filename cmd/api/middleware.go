package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"selling-app/internal/auth"
	"selling-app/internal/features/users"
	"selling-app/internal/shared/consts"
	mainErrors "selling-app/internal/shared/errors/main"
	"strings"

	"github.com/k0kubun/pp"
)

func (app *application) RequireAuthMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract token from headers
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				mainErrors.UnauthorizedErrorResponse(w, r, fmt.Errorf("Authorization header is required"))
				return
			}

			// Handle both "Bearer token" and direct token formats
			tokenString := strings.TrimSpace(authHeader)
			if strings.HasPrefix(strings.ToLower(tokenString), "bearer ") {
				tokenString = strings.TrimSpace(tokenString[7:])
			}

			_, err := auth.VerifyToken(tokenString)
			if err != nil {
				mainErrors.UnauthorizedErrorResponse(
					w, r, fmt.Errorf("Invalid or expired token"),
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func (app *application) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := users.GetUserFromContext(r.Context())
		if err != nil {
			mainErrors.UnauthorizedErrorResponse(w, r, err)
		}

		allowed, err := app.checkRole(r.Context(), user, consts.ADMIN_ROLE)
		if err != nil {
			if errors.Is(err, mainErrors.ErrNotFound) {
				mainErrors.NotFoundResponse(w, r, err)
				return
			}

			mainErrors.InternalServerError(w, r, err)
			return
		}

		if !allowed {
			mainErrors.ForbiddenResponse(w, r, errors.New("forbiden"))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (app *application) checkRole(
	ctx context.Context,
	user *users.User,
	roleName string,
) (bool, error) {
	role, err := app.handlers.Roles.FindByName(ctx, roleName)
	pp.Println(role)
	if err != nil {
		return false, err
	}

	return role.Name == user.Role.Name, nil
}
