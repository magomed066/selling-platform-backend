package userDTO

type LoginUserPayload struct {
	Email    string `json:"email" validate:"required" example:"jane@example.com"`
	Password string `json:"password" validate:"required" example:"example-password"`
}
