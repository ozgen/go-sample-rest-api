package controller

import (
	"errors"
	"fmt"
	"go-sample-rest-api/internal/auth"
	"go-sample-rest-api/internal/user/dto"
	"go-sample-rest-api/internal/user/service"
	"go-sample-rest-api/utils"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
)

type Handler struct {
	service service.UserService
}

func NewHandler(userService service.UserService) *Handler {
	return &Handler{service: userService}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/login", h.handleLogin).Methods("POST")
	router.HandleFunc("/register", h.handleRegister).Methods("POST")

	// admin routes
	router.HandleFunc("/users/{userID}", auth.WithJWTAuth(h.handleGetUser, h.service)).Methods(http.MethodGet)
}

// handleLogin godoc
// @Summary User login
// @Description Login with email and password.
// @Tags auth
// @Accept json
// @Produce json
// @Param user body dto.LoginUserPayload true "Login Credentials"
// @Success 200 {object} map[string]string "token: JWT Token on successful login."
// @Failure 400 {object} dto.HTTPError "Bad Request when the payload is invalid."
// @Failure 404 {object} dto.HTTPError "Not Found, invalid email or password."
// @Failure 500 {object} dto.HTTPError "Internal Server Error"
// @Router /login [post]
func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	var user dto.LoginUserPayload
	if err := utils.ParseJSON(r, &user); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if err := utils.Validate.Struct(user); err != nil {
		errors := err.(validator.ValidationErrors)
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("invalid payload: %v", errors))
		return
	}

	token, err := h.service.Login(r.Context(), user)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]string{"token": token})
}

// handleRegister godoc
// @Summary Register a new user
// @Description Register a new user with name, email, and password.
// @Tags auth
// @Accept json
// @Produce json
// @Param user body dto.RegisterUserPayload true "Register Information"
// @Success 201 {object} nil "Successfully registered and no content returned."
// @Failure 400 {object} dto.HTTPError "Bad Request if the payload is invalid or user exists."
// @Failure 500 {object} dto.HTTPError "Internal Server Error if database error occurs."
// @Router /register [post]
func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
	var user dto.RegisterUserPayload
	if err := utils.ParseJSON(r, &user); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if err := utils.Validate.Struct(user); err != nil {
		errors := err.(validator.ValidationErrors)
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("invalid payload: %v", errors))
		return
	}

	if err := h.service.Register(r.Context(), user); err != nil {
		writeServiceError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusCreated, nil)
}

// GetUser godoc
// @Summary Get a user by ID
// @Description Get detailed information about a user.
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} model.User "Successful retrieval of user detail."
// @Failure 400 {object} dto.HTTPError "Bad Request if user ID is missing or invalid."
// @Failure 404 {object} dto.HTTPError "Not Found if user does not exist."
// @Failure 500 {object} dto.HTTPError "Internal Server Error"
// @Router /users/{id} [get]
func (h *Handler) handleGetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	str, ok := vars["userID"]
	if !ok {
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("missing user ID"))
		return
	}

	userID, err := strconv.Atoi(str)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("invalid user ID"))
		return
	}

	user, err := h.service.GetUserByID(r.Context(), userID)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	utils.WriteJSON(w, http.StatusOK, user)
}

func writeServiceError(w http.ResponseWriter, err error) {
	var badRequest *service.BadRequestError
	if errors.As(err, &badRequest) {
		utils.WriteError(w, http.StatusBadRequest, err)
		return
	}
	utils.WriteError(w, http.StatusInternalServerError, err)
}
