package controller

import "github.com/gorilla/mux"

type CameraMetadataController interface {
	RegisterRoutes(*mux.Router)
}
