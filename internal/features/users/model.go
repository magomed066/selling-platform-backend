package users

import "selling-app/internal/features/roles"

type User struct {
	ID         int64
	FirstName  string `json:"firstName"`
	LastName   string `json:"lastNameName"`
	MiddleName string `json:"middleName"`

	RoleID   int64      `json:"-"`
	Role     roles.Role `json:"role"`
	Email    string     `json:"email"`
	Phone    string     `json:"phone"`
	Password string     `json:"-"`

	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type UserWithAuthToken struct {
	User        User   `json:"user"`
	AccessToken string `json:"accessToken"`
}
