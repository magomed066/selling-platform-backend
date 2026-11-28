package db

import (
	"database/sql"
	"fmt"
	"selling-app/internal/env"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func Seed(db *sql.DB) error {
	email := strings.TrimSpace(env.GetString("ADMIN_EMAIL"))
	password := env.GetString("ADMIN_PASSWORD")

	if email == "" || password == "" {
		return fmt.Errorf("ADMIN_EMAIL and ADMIN_PASSWORD must be set")
	}

	var roleID int64
	err := db.QueryRow(
		`SELECT id FROM roles WHERE name = 'admin'`,
	).Scan(&roleID)
	if err != nil {
		return fmt.Errorf("find admin role: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	_, err = db.Exec(`
		INSERT INTO users (first_name, last_name, email, password, role_id)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (email) DO NOTHING
	`, "Admin", "Portal", email, hash, roleID)
	if err != nil {
		return fmt.Errorf("seed admin user: %w", err)
	}

	// Verify that an existing account with this email is an admin.
	var existingRoleID int64
	err = db.QueryRow(
		`SELECT role_id FROM users WHERE email = $1`,
		email,
	).Scan(&existingRoleID)
	if err != nil {
		return fmt.Errorf("verify admin user: %w", err)
	}
	if existingRoleID != roleID {
		return fmt.Errorf("admin email belongs to an existing non-admin user")
	}

	return nil
}
