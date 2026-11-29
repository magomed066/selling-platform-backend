package users

import (
	"context"
	"database/sql"
	"errors"
	userDTO "selling-app/internal/features/users/dto"
	usersSql "selling-app/internal/features/users/sql"
	"selling-app/internal/shared/consts"
	usersErrors "selling-app/internal/shared/errors/users"
)

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) repository {
	return repository{
		db: db,
	}
}

func (r *repository) CreateUser(ctx context.Context, user *User) error {
	ctx, cancel := context.WithTimeout(ctx, consts.QueryTimeoutDuration)
	defer cancel()

	err := r.db.QueryRowContext(
		ctx,
		usersSql.CreateUserSql,
		user.FirstName,
		user.LastName,
		user.MiddleName,
		user.Email,
		user.Phone,
		user.Password,
		user.RoleID,
	).Scan(
		&user.ID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err.Error() == `pq: duplicate key value violates unique constraint "users_email_key" (23505)` {
			return usersErrors.ErrDuplicateEmail
		}

		return err
	}

	return nil
}

func (r *repository) Login(ctx context.Context, payload userDTO.LoginUserPayload) (User, error) {
	ctx, cancel := context.WithTimeout(ctx, consts.QueryTimeoutDuration)
	defer cancel()

	var user User

	err := r.db.QueryRowContext(
		ctx,
		usersSql.LoginUserSql,
		payload.Email,
	).Scan(
		&user.FirstName,
		&user.LastName,
		&user.MiddleName,
		&user.Email,
		&user.Password,
		&user.Phone,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, usersErrors.UserNotFound
		}

		return User{}, err
	}

	return user, nil
}
