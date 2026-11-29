package controller

import "github.com/gorilla/mux"

type UserController interface {
	RegisterRoutes(*mux.Router)
}
