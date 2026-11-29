package service_test

import (
	"context"
	"errors"
	"go-sample-rest-api/internal/user/dto"
	"go-sample-rest-api/internal/user/model"
	"go-sample-rest-api/internal/user/service"
	authmocks "go-sample-rest-api/mocks/auth"
	repomocks "go-sample-rest-api/mocks/user/repository"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestServiceLogin(t *testing.T) {
	const email, password, hash, secret = "user@example.com", "password", "hash", "secret"
	tokenError := errors.New("signing failed")

	tests := []struct {
		name        string
		user        *model.User
		lookupError error
		match       bool
		signError   error
		wantToken   string
		wantError   string
	}{
		{name: "success", user: &model.User{ID: 42, Password: hash}, match: true, wantToken: "token"},
		{name: "lookup failed", lookupError: errors.New("lookup failed"), wantError: "not found, invalid email or password"},
		{name: "nil user", wantError: "not found, invalid email or password"},
		{name: "incorrect password", user: &model.User{ID: 42, Password: hash}, wantError: "invalid email or password"},
		{name: "signing failed", user: &model.User{ID: 42, Password: hash}, match: true, signError: tokenError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			repo := repomocks.NewMockUserRepository(t)
			auth := authmocks.NewMockAuthenticator(t)
			repo.EXPECT().GetUserByEmail(ctx, email).Return(test.user, test.lookupError).Once()
			if test.user != nil {
				auth.EXPECT().ComparePasswords(hash, []byte(password)).Return(test.match).Once()
			}
			if test.match {
				auth.EXPECT().CreateJWT([]byte(secret), test.user.ID).Return(test.wantToken, test.signError).Once()
			}

			token, err := service.New(repo, auth, secret).Login(ctx, dto.LoginUserPayload{
				Email: email, Password: password,
			})
			require.Equal(t, test.wantToken, token)
			switch {
			case test.wantError != "":
				var badRequest *service.BadRequestError
				require.ErrorAs(t, err, &badRequest)
				require.Equal(t, test.wantError, badRequest.Error())
			case test.signError != nil:
				require.ErrorIs(t, err, test.signError)
			default:
				require.NoError(t, err)
			}
		})
	}
}

func TestServiceRegister(t *testing.T) {
	payload := dto.RegisterUserPayload{
		FirstName: "First", LastName: "Last", Email: "user@example.com", Password: "password",
	}
	notFound := errors.New("user not found")
	hashError := errors.New("hash failed")
	createError := errors.New("insert failed")

	t.Run("existing user", func(t *testing.T) {
		ctx := t.Context()
		repo := repomocks.NewMockUserRepository(t)
		auth := authmocks.NewMockAuthenticator(t)
		repo.EXPECT().GetUserByEmail(ctx, payload.Email).Return(&model.User{ID: 1}, nil).Once()

		var badRequest *service.BadRequestError
		require.ErrorAs(t, service.New(repo, auth, "").Register(ctx, payload), &badRequest)
		require.Equal(t, "user with email user@example.com already exists", badRequest.Error())
	})

	t.Run("canceled lookup", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		repo := repomocks.NewMockUserRepository(t)
		auth := authmocks.NewMockAuthenticator(t)
		repo.EXPECT().GetUserByEmail(ctx, payload.Email).Return(nil, context.Canceled).Once()

		require.ErrorIs(t, service.New(repo, auth, "").Register(ctx, payload), context.Canceled)
	})

	for _, test := range []struct {
		name      string
		hashErr   error
		createErr error
	}{
		{name: "success"},
		{name: "hash failed", hashErr: hashError},
		{name: "insert failed", createErr: createError},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			repo := repomocks.NewMockUserRepository(t)
			auth := authmocks.NewMockAuthenticator(t)
			repo.EXPECT().GetUserByEmail(ctx, payload.Email).Return(nil, notFound).Once()
			auth.EXPECT().HashPassword(payload.Password).Return("hash", test.hashErr).Once()
			if test.hashErr == nil {
				repo.EXPECT().CreateUser(ctx, model.User{
					FirstName: payload.FirstName, LastName: payload.LastName,
					Email: payload.Email, Password: "hash",
				}).Return(test.createErr).Once()
			}

			err := service.New(repo, auth, "").Register(ctx, payload)
			if test.hashErr != nil {
				require.ErrorIs(t, err, test.hashErr)
			} else {
				require.ErrorIs(t, err, test.createErr)
			}
		})
	}
}

func TestServiceGetUserByID(t *testing.T) {
	ctx := t.Context()
	repo := repomocks.NewMockUserRepository(t)
	user := &model.User{ID: 42}
	repo.EXPECT().GetUserByID(ctx, user.ID).Return(user, nil).Once()

	got, err := service.New(repo, nil, "").GetUserByID(ctx, user.ID)
	require.NoError(t, err)
	require.Equal(t, user, got)
}
