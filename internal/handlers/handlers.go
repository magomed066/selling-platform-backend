package handlers

import (
	"database/sql"
	"selling-app/internal/features/roles"
	"selling-app/internal/features/users"
)

type Handlers struct {
	Users users.Handler
	Roles roles.Handler
}

func NewHandlers(db *sql.DB) Handlers {
	usersRepository := users.NewRepository(db)
	usersService := users.NewService(usersRepository)
	usersHandler := users.NewHandler(usersService)

	rolesRepository := roles.NewRepository(db)
	rolesService := roles.NewService(rolesRepository)
	rolesHandler := roles.NewHandler(rolesService)

	return Handlers{
		Users: usersHandler,
		Roles: rolesHandler,
	}
}
