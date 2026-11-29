package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go-sample-rest-api/internal/user/dto"
	"go-sample-rest-api/internal/user/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/mock"
)

func TestUserService(t *testing.T) {
	t.Run("should fail if the user ID is not a number", func(t *testing.T) {
		// arrange
		mockUserStore := new(mockUserStore)
		mockAuth := new(MockAuthenticator)
		handler := newTestHandler(mockUserStore, mockAuth)
		req, err := http.NewRequest(http.MethodGet, "/user/abc", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := mux.NewRouter()

		// act
		router.HandleFunc("/user/{userID}", handler.handleGetUser).Methods(http.MethodGet)
		router.ServeHTTP(rr, req)

		// assert
		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected status code %d, got %d", http.StatusBadRequest, rr.Code)
		}
	})

	t.Run("should handle get user by ID", func(t *testing.T) {
		// arrange
		mockUserStore := new(mockUserStore)
		mockAuth := new(MockAuthenticator)

		handler := newTestHandler(mockUserStore, mockAuth)
		// Set up mock response
		expectedUser := &model.User{ID: 42, FirstName: "John Doe"}
		mockUserStore.On("GetUserByID", mock.Anything, 42).Return(expectedUser, nil)

		// act
		req, err := http.NewRequest(http.MethodGet, "/user/42", nil)
		// assert
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := mux.NewRouter()

		router.HandleFunc("/user/{userID}", handler.handleGetUser).Methods(http.MethodGet)

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status code %d, got %d", http.StatusOK, rr.Code)
		}

		// Additional check to assert the response content if necessary
		var user model.User
		if err := json.Unmarshal(rr.Body.Bytes(), &user); err != nil {
			t.Fatal("failed to unmarshal response")
		}
		if user.ID != expectedUser.ID {
			t.Errorf("expected user ID %d, got %d", expectedUser.ID, user.ID)
		}

		// Ensure mock expectations are met
		mockUserStore.AssertExpectations(t)
	})
	t.Run("should handle login with correct credentials", func(t *testing.T) {
		// arrange
		mockUserStore := new(mockUserStore)
		mockAuth := new(MockAuthenticator)

		handler := newTestHandler(mockUserStore, mockAuth)

		email := "test@test.com"
		user := dto.LoginUserPayload{
			Email:    email,
			Password: "test123",
		}
		mockUser := &model.User{
			Email:    email,
			Password: "hashedPassword123", // assuming you are storing hashed passwords
			ID:       1,
		}

		expectedToken := "dummyToken123"
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		// Correct mock setup
		mockAuth.On("ComparePasswords", mock.Anything, mock.Anything).Return(true)
		mockAuth.On("CreateJWT", mock.Anything, mock.Anything).Return(expectedToken, nil)
		mockUserStore.On("GetUserByEmail", mock.MatchedBy(func(got context.Context) bool {
			return got.Done() == ctx.Done()
		}), email).Return(mockUser, nil)

		userData, err := json.Marshal(user)
		if err != nil {
			t.Fatal(err)
		}

		// act
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "/login", bytes.NewBuffer(userData))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		router := mux.NewRouter()
		router.HandleFunc("/login", handler.handleLogin).Methods(http.MethodPost)
		router.ServeHTTP(rr, req)

		// assert
		if rr.Code != http.StatusOK {
			t.Errorf("expected status code %d, got %d", http.StatusOK, rr.Code)
		}

		// Verify that all expectations were met
		mockAuth.AssertExpectations(t)
	})
	t.Run("invalid JSON payload", func(t *testing.T) {
		// arrange
		mockUserStore := new(mockUserStore)
		mockAuth := new(MockAuthenticator)

		handler := newTestHandler(mockUserStore, mockAuth)

		// act
		req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBufferString("{invalid json"))
		rr := httptest.NewRecorder()
		handler.handleLogin(rr, req)

		// assert
		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})

	t.Run("validation customerrors on payload", func(t *testing.T) {
		// arrange
		mockUserStore := new(mockUserStore)
		mockAuth := new(MockAuthenticator)

		handler := newTestHandler(mockUserStore, mockAuth)
		mockUserStore.On("GetUserByEmail", mock.Anything, mock.Anything).Return(nil, fmt.Errorf("not found"))

		user := dto.LoginUserPayload{
			Email:    "", // Empty email to trigger validation error
			Password: "",
		}
		userData, _ := json.Marshal(user)
		// act
		req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(userData))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		handler.handleLogin(rr, req)

		// assert
		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})

	t.Run("user not found in database", func(t *testing.T) {
		// arrange
		mockUserStore := new(mockUserStore)
		mockAuth := new(MockAuthenticator)

		handler := newTestHandler(mockUserStore, mockAuth)

		testEmail := "nonexistent@test.com"
		mockUserStore.On("GetUserByEmail", mock.Anything, mock.Anything).Return(nil, fmt.Errorf("user not found"))

		// act
		req, _ := http.NewRequest(http.MethodPost, "/login", strings.NewReader(fmt.Sprintf(`{"email":"%s","password":"password123"}`, testEmail)))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.handleLogin(rr, req)

		// assert
		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})

	t.Run("incorrect password", func(t *testing.T) {
		// arrange
		mockUserStore := new(mockUserStore)
		mockAuth := new(MockAuthenticator)

		handler := newTestHandler(mockUserStore, mockAuth)

		hashedPassword := "$2a$12$examplebcryptpasswordhash"
		mockUserStore.On("GetUserByEmail", mock.Anything, "test@test.com").Return(&model.User{Password: hashedPassword}, nil)
		mockAuth.On("ComparePasswords", hashedPassword, []byte("wrongpassword")).Return(false)

		user := dto.LoginUserPayload{
			Email:    "test@test.com",
			Password: "wrongpassword",
		}
		userData, _ := json.Marshal(user)

		// act
		req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(userData))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.handleLogin(rr, req)

		// assert
		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})

	t.Run("failure to create JWT", func(t *testing.T) {
		// arrange
		mockUserStore := new(mockUserStore)
		mockAuth := new(MockAuthenticator)

		handler := newTestHandler(mockUserStore, mockAuth)

		hashedPassword := "$2a$12$examplebcryptpasswordhash"
		mockUserStore.On("GetUserByEmail", mock.Anything, "test@test.com").Return(&model.User{ID: 1, Password: hashedPassword}, nil)
		mockAuth.On("ComparePasswords", hashedPassword, []byte("password123")).Return(true)
		mockAuth.On("CreateJWT", mock.Anything, 1).Return("", fmt.Errorf("error creating token"))

		user := dto.LoginUserPayload{
			Email:    "test@test.com",
			Password: "password123",
		}
		userData, _ := json.Marshal(user)

		// act
		req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(userData))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.handleLogin(rr, req)

		// assert
		if status := rr.Code; status != http.StatusInternalServerError {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusInternalServerError)
		}
	})
	// TODO: 18-07-24 ozgen : add register tests
}
