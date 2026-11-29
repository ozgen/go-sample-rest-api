package controller

import (
	"go-sample-rest-api/config"
	"go-sample-rest-api/internal/auth"
	"go-sample-rest-api/internal/user/repository"
	"go-sample-rest-api/internal/user/service"
	authmocks "go-sample-rest-api/mocks/auth"
	repomocks "go-sample-rest-api/mocks/user/repository"
)

type mockUserStore = repomocks.MockUserRepository

type MockAuthenticator = authmocks.MockAuthenticator

func newTestHandler(store repository.UserRepository, authenticator auth.Authenticator) *Handler {
	return NewHandler(service.New(store, authenticator, config.Envs.JWTSecret))
}
