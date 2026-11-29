package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"go-sample-rest-api/config"
	"go-sample-rest-api/internal/user/model"
	authmocks "go-sample-rest-api/mocks/auth"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

func TestCreateJWT(t *testing.T) {
	secret := []byte("secret")

	token, err := CreateJWT(secret, 1)
	if err != nil {
		t.Errorf("error creating JWT: %v", err)
	}

	if token == "" {
		t.Error("expected token to be not empty")
	}
}

func TestValidateJWTDefault(t *testing.T) {
	t.Run("accepts a token signed for this server", func(t *testing.T) {
		token, err := NewAuthenticator().CreateJWT([]byte(config.Envs.JWTSecret), 42)
		require.NoError(t, err)

		parsed, err := validateJWTDefault(token)
		require.NoError(t, err)
		require.True(t, parsed.Valid)
		require.Equal(t, "42", parsed.Claims.(jwt.MapClaims)["userID"])
	})

	t.Run("rejects an unsupported signing method", func(t *testing.T) {
		_, key, err := ed25519.GenerateKey(rand.Reader)
		require.NoError(t, err)
		token, err := jwt.NewWithClaims(jwt.SigningMethodEdDSA, jwt.MapClaims{"userID": "42"}).SignedString(key)
		require.NoError(t, err)

		_, err = validateJWTDefault(token)
		require.ErrorContains(t, err, "unexpected signing method: EdDSA")
	})
}

func TestGetUserIDFromContextWithoutUser(t *testing.T) {
	require.Equal(t, -1, GetUserIDFromContext(t.Context()))
}

func TestWithJWTAuth(t *testing.T) {
	originalValidator := validateJWT
	t.Cleanup(func() { validateJWT = originalValidator })
	// Handler that will be wrapped by the middleware
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := GetUserIDFromContext(r.Context())
		if userID != 1 {
			t.Errorf("Expected user ID 1, got %d", userID)
		}
		w.WriteHeader(http.StatusOK) // Ensure a response code is set for successful requests
	})

	// Define test scenarios
	tests := []struct {
		name         string
		token        string
		setupFunc    func() jwtValidatorFunc
		expectedCode int
		lookupError  error
	}{
		{
			name:  "Valid Token",
			token: "valid_token",
			setupFunc: func() jwtValidatorFunc {
				return func(tokenString string) (*jwt.Token, error) {
					return &jwt.Token{
						Valid: true,
						Claims: jwt.MapClaims{
							"userID": "1",
						},
					}, nil
				}
			},
			expectedCode: http.StatusOK,
		},
		{
			name:  "Unverified token",
			token: "unverified_token",
			setupFunc: func() jwtValidatorFunc {
				return func(string) (*jwt.Token, error) {
					return &jwt.Token{Valid: false}, nil
				}
			},
			expectedCode: http.StatusForbidden,
		},
		{
			name:  "User lookup failed",
			token: "valid_token",
			setupFunc: func() jwtValidatorFunc {
				return func(string) (*jwt.Token, error) {
					return &jwt.Token{Valid: true, Claims: jwt.MapClaims{"userID": "1"}}, nil
				}
			},
			expectedCode: http.StatusForbidden,
			lookupError:  errors.New("user not found"),
		},
		{
			name:  "Invalid Token",
			token: "invalid_token",
			setupFunc: func() jwtValidatorFunc {
				return func(tokenString string) (*jwt.Token, error) {
					return nil, fmt.Errorf("unexpected signing method: alg")
				}
			},
			expectedCode: http.StatusForbidden,
		},
		{
			name:  "No Token",
			token: "",
			setupFunc: func() jwtValidatorFunc {
				return func(tokenString string) (*jwt.Token, error) {
					return nil, fmt.Errorf("no token")
				}
			},
			expectedCode: http.StatusForbidden,
		},
		{
			name:  "Token With Invalid UserID",
			token: "bad_userid_token",
			setupFunc: func() jwtValidatorFunc {
				return func(tokenString string) (*jwt.Token, error) {
					return &jwt.Token{
						Valid: true,
						Claims: jwt.MapClaims{
							"userID": "abc", // Non-integer userID
						},
					}, nil
				}
			},
			expectedCode: http.StatusForbidden,
		},
	}

	// Run the test cases
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			validateJWT = tc.setupFunc() // Setup the JWT validation function

			req, _ := http.NewRequest("GET", "/some-path", nil)
			if tc.token != "" {
				req.Header.Add("Authorization", "Bearer "+tc.token)
			}
			rr := httptest.NewRecorder()
			mockStore := authmocks.NewMockUserLookup(t)
			if tc.expectedCode == http.StatusOK {
				mockStore.EXPECT().GetUserByID(req.Context(), 1).Return(&model.User{ID: 1}, nil).Once()
			} else if tc.lookupError != nil {
				mockStore.EXPECT().GetUserByID(req.Context(), 1).Return(nil, tc.lookupError).Once()
			}
			handler := WithJWTAuth(testHandler, mockStore)
			handler.ServeHTTP(rr, req)

			if status := rr.Code; status != tc.expectedCode {
				t.Errorf("%s: expected HTTP status %v, got %v", tc.name, tc.expectedCode, status)
			}
		})
	}
}
