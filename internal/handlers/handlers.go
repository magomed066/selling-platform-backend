package handlers

import (
	"database/sql"
	"selling-app/internal/features/users"
)

type Handlers struct {
	Users users.Handler
}

func NewHandlers(db *sql.DB) Handlers {
	usersRepository := users.NewRepository(db)
	usersService := users.NewService(usersRepository)
	usersHandler := users.NewHandler(usersService)

	return Handlers{
		Users: usersHandler,
	}
}
