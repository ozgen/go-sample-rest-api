package service

import (
	"context"
	"go-sample-rest-api/internal/user/dto"
	"go-sample-rest-api/internal/user/model"
)

type UserService interface {
	Login(ctx context.Context, payload dto.LoginUserPayload) (string, error)
	Register(ctx context.Context, payload dto.RegisterUserPayload) error
	GetUserByID(ctx context.Context, id int) (*model.User, error)
}
