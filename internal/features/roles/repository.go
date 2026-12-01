package roles

import (
	"context"
	"database/sql"
	"errors"
	rolesSql "selling-app/internal/features/roles/sql"
	mainErrors "selling-app/internal/shared/errors/main"
)

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) repository {
	return repository{
		db: db,
	}
}

func (r *repository) GetByName(ctx context.Context, roleName string) (Role, error) {
	role := Role{}

	err := r.db.QueryRowContext(ctx, rolesSql.GetRoleByNameSql, roleName).Scan(
		&role.ID,
		&role.Name,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Role{}, mainErrors.ErrNotFound
		}
		return Role{}, nil
	}

	return role, nil
}
