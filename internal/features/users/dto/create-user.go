package userDTO

type RegisterUserPayload struct {
	FirstName  string `json:"firstName" validate:"required,max=100" maxLength:"100" example:"Jane"`
	Lastname   string `json:"lastName" validate:"required,max=255" maxLength:"255" example:"Doe"`
	MiddleName string `json:"middleName" validate:"required,max=255" maxLength:"255" example:"Smith"`
	Phone      string `json:"phone" validate:"required,max=255" maxLength:"255" example:"+79399999999"`
	Email      string `json:"email" validate:"email,required" format:"email" example:"jane@example.com"`
	Password   string `json:"password" validate:"required,min=3,max=72" minLength:"3" maxLength:"72" example:"example-password"`
	RoleID     int64  `json:"roleID" validate:"required"`
}
