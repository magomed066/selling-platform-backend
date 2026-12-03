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

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return Repository{
		db: db,
	}
}

func (r *Repository) CreateUser(ctx context.Context, user *User) error {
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

func (r *Repository) Login(ctx context.Context, payload userDTO.LoginUserPayload) (User, error) {
	ctx, cancel := context.WithTimeout(ctx, consts.QueryTimeoutDuration)
	defer cancel()

	var user User

	err := r.db.QueryRowContext(
		ctx,
		usersSql.LoginUserSql,
		payload.Email,
	).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.MiddleName,
		&user.Email,
		&user.Password,
		&user.Phone,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.Role.ID,
		&user.Role.Name,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, usersErrors.UserNotFound
		}

		return User{}, err
	}

	return user, nil
}

func (r *Repository) GetByID(ctx context.Context, userID int64) (User, error) {
	ctx, cancel := context.WithTimeout(ctx, consts.QueryTimeoutDuration)
	defer cancel()

	var user User

	err := r.db.QueryRowContext(
		ctx,
		usersSql.GetUserByIDSql,
		userID,
	).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.MiddleName,
		&user.Email,
		&user.Phone,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.Role.ID,
		&user.Role.Name,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, usersErrors.UserNotFound
		}

		return User{}, err
	}

	return user, nil
}

func (r *Repository) GetAll(ctx context.Context) ([]User, error) {
	ctx, cancel := context.WithTimeout(ctx, consts.QueryTimeoutDuration)
	defer cancel()

	var users []User

	rows, err := r.db.QueryContext(
		ctx,
		usersSql.GetUsersSQL,
	)
	if err != nil {
		return []User{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var user User

		err := rows.Scan(
			&user.ID,
			&user.FirstName,
			&user.LastName,
			&user.MiddleName,
			&user.Phone,
			&user.Email,
			&user.CreatedAt,
			&user.UpdatedAt,
			&user.Role.ID,
			&user.Role.Name,
		)
		if err != nil {
			return []User{}, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return []User{}, err
	}

	return users, nil
}
