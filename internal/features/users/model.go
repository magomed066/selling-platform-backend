package users

type User struct {
	ID         int64
	FirstName  string `json:"firstName"`
	LastName   string `json:"lastNameName"`
	MiddleName string `json:"middleName"`

	RoleID   int64  `json:"roleID"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"-"`

	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type UserWithToken struct {
	*User
	Token string `json:"-"`
}
