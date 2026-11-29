package api

import (
	"context"
	"fmt"
	"go-sample-rest-api/config"
	_ "go-sample-rest-api/docs"
	"go-sample-rest-api/internal/auth"
	cameraController "go-sample-rest-api/internal/camerametadata/controller"
	cameraRepository "go-sample-rest-api/internal/camerametadata/repository"
	cameraService "go-sample-rest-api/internal/camerametadata/service"
	"go-sample-rest-api/internal/metrics"
	db2 "go-sample-rest-api/internal/providers/db"
	"go-sample-rest-api/internal/providers/storage"
	"go-sample-rest-api/internal/user/controller"
	"go-sample-rest-api/internal/user/repository"
	"go-sample-rest-api/internal/user/service"
	"go-sample-rest-api/logging"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
	httpSwagger "github.com/swaggo/http-swagger"
)

type APIServer struct {
	address      string
	db           db2.DB
	azureStorage storage.ImageStore
}

func NewAPIServer(addr string, db db2.DB, azureStorage storage.ImageStore) *APIServer {
	return &APIServer{
		address:      addr,
		db:           db,
		azureStorage: azureStorage,
	}
}

func (s *APIServer) Run() error {
	log := logging.GetLogger()
	telemetry, err := metrics.New()
	if err != nil {
		return fmt.Errorf("initialize metrics: %w", err)
	}
	defer telemetry.Shutdown(context.Background())

	log.WithFields(logrus.Fields{
		"address": s.address,
	}).Info("Listening on")

	return http.ListenAndServe(s.address, s.newRouter(telemetry))
}

func (s *APIServer) newRouter(telemetry *metrics.Metrics) *mux.Router {
	router := mux.NewRouter()
	subrouter := router.PathPrefix("/api/v1").Subrouter()
	subrouter.Use(telemetry.Middleware())

	// user
	userStore := repository.NewStore(s.db)
	userService := service.New(userStore, auth.NewAuthenticator(), config.Envs.JWTSecret)
	var userController controller.UserController = controller.NewHandler(userService)
	userController.RegisterRoutes(subrouter)

	// cameraMetadata
	cameraStore := cameraRepository.NewStore(s.db)
	cameras := cameraService.New(cameraStore, s.azureStorage, config.Envs.AzureContainerName)
	var cameraRoutes cameraController.CameraMetadataController = cameraController.NewHandler(cameras)
	cameraRoutes.RegisterRoutes(subrouter)

	// Serve static files
	subrouter.HandleFunc("/swagger.json", serveSwaggerFile).Methods(http.MethodGet)
	subrouter.PathPrefix("/documentation/").Handler(httpSwagger.WrapHandler)
	// metrics
	router.Handle("/metrics", telemetry.Handler())

	return router
}

func serveSwaggerFile(w http.ResponseWriter, r *http.Request) {
	// Path to the swagger file
	swaggerFilePath := "./docs/swagger.json"

	swaggerFile, err := os.ReadFile(swaggerFilePath)
	if err != nil {
		http.Error(w, "Failed to read swagger file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(swaggerFile)
}
