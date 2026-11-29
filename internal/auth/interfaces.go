package auth

import (
	"context"
	"go-sample-rest-api/internal/user/model"
)

type Authenticator interface {
	CreateJWT(secret []byte, userID int) (string, error)
	HashPassword(password string) (string, error)
	ComparePasswords(hashed string, plain []byte) bool
}

type UserLookup interface {
	GetUserByID(ctx context.Context, id int) (*model.User, error)
}
