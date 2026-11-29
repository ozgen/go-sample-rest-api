package service

import (
	"context"
	"fmt"
	"go-sample-rest-api/internal/auth"
	"go-sample-rest-api/internal/user/dto"
	"go-sample-rest-api/internal/user/model"
	"go-sample-rest-api/internal/user/repository"
)

type BadRequestError struct {
	message string
}

func (e *BadRequestError) Error() string {
	return e.message
}

type Service struct {
	repository repository.UserRepository
	auth       auth.Authenticator
	jwtSecret  string
}

func New(repo repository.UserRepository, authenticator auth.Authenticator, jwtSecret string) *Service {
	return &Service{repository: repo, auth: authenticator, jwtSecret: jwtSecret}
}

func (s *Service) Login(ctx context.Context, payload dto.LoginUserPayload) (string, error) {
	user, err := s.repository.GetUserByEmail(ctx, payload.Email)
	if err != nil || user == nil {
		return "", &BadRequestError{message: "not found, invalid email or password"}
	}
	if !s.auth.ComparePasswords(user.Password, []byte(payload.Password)) {
		return "", &BadRequestError{message: "invalid email or password"}
	}

	return s.auth.CreateJWT([]byte(s.jwtSecret), user.ID)
}

func (s *Service) Register(ctx context.Context, payload dto.RegisterUserPayload) error {
	_, err := s.repository.GetUserByEmail(ctx, payload.Email)
	if err == nil {
		return &BadRequestError{message: fmt.Sprintf("user with email %s already exists", payload.Email)}
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	hashedPassword, err := s.auth.HashPassword(payload.Password)
	if err != nil {
		return err
	}

	return s.repository.CreateUser(ctx, model.User{
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
		Email:     payload.Email,
		Password:  hashedPassword,
	})
}

func (s *Service) GetUserByID(ctx context.Context, id int) (*model.User, error) {
	return s.repository.GetUserByID(ctx, id)
}
