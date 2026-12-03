package users

import (
	"context"
	userDTO "selling-app/internal/features/users/dto"

	"golang.org/x/crypto/bcrypt"
)

type service struct {
	repository Repository
}

func NewService(repo Repository) service {
	return service{
		repository: repo,
	}
}

func (s *service) CreateUser(ctx context.Context, payload userDTO.RegisterUserPayload) (*User, error) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(payload.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}

	user := &User{
		FirstName:  payload.FirstName,
		LastName:   payload.Lastname,
		MiddleName: payload.MiddleName,
		Phone:      payload.Phone,
		Email:      payload.Email,
		RoleID:     payload.RoleID,
		Password:   string(hash),
	}

	err = s.repository.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *service) Login(ctx context.Context, payload userDTO.LoginUserPayload) (User, error) {
	return s.repository.Login(ctx, payload)
}

func (s *service) GetByID(ctx context.Context, userID int64) (User, error) {
	return s.repository.GetByID(ctx, userID)
}

func (s *service) GetAll(ctx context.Context) ([]User, error) {
	return s.repository.GetAll(ctx)
}
