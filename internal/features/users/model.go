package users

type User struct {
	ID         uint
	FirstName  string `json:"firstName"`
	LastName   string `json:"lastNameName"`
	MiddleName string `json:"middleName"`

	Role     string `json:"role"`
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
