package api

import (
	"context"
	"encoding/json"
	"go-sample-rest-api/internal/metrics"
	dbmocks "go-sample-rest-api/mocks/providers/db"
	storagemocks "go-sample-rest-api/mocks/providers/storage"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAPIServerRoutes(t *testing.T) {
	server := NewAPIServer("", dbmocks.NewMockDB(t), storagemocks.NewMockImageStore(t))
	telemetry, err := metrics.New()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, telemetry.Shutdown(context.Background())) })
	router := server.newRouter(telemetry)

	tests := []struct {
		name, method, path string
		wantStatus         int
	}{
		{"unknown route", http.MethodGet, "/api/v1/some-route", http.StatusNotFound},
		{"login is registered", http.MethodPost, "/api/v1/login", http.StatusBadRequest},
		{"camera metadata is registered", http.MethodPost, "/api/v1/camera_metadata", http.StatusBadRequest},
		{"metrics is registered", http.MethodGet, "/metrics", http.StatusOK},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(test.method, test.path, nil)
			router.ServeHTTP(response, request)
			require.Equal(t, test.wantStatus, response.Code)
		})
	}

	t.Run("Swagger JSON is served", func(t *testing.T) {
		t.Chdir("../..")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/swagger.json", nil))
		require.Equal(t, http.StatusOK, response.Code)
		require.Equal(t, "application/json", response.Header().Get("Content-Type"))
		require.True(t, json.Valid(response.Body.Bytes()))
	})

	t.Run("missing Swagger file returns an error", func(t *testing.T) {
		t.Chdir(t.TempDir())
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/swagger.json", nil))
		require.Equal(t, http.StatusInternalServerError, response.Code)
		require.Contains(t, response.Body.String(), "Failed to read swagger file")
	})

	t.Run("exports OpenTelemetry API and process metrics", func(t *testing.T) {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/camera_metadata/not-a-uuid", nil))
		require.Equal(t, http.StatusBadRequest, response.Code)

		response = httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		require.Equal(t, http.StatusOK, response.Code)
		body := response.Body.String()
		require.Contains(t, body, "go_goroutines")
		require.Contains(t, body, "process_cpu_seconds_total")
		require.Regexp(t, `(?m)^http_server_request_duration_seconds_count\{[^\n]*http_response_status_code="400"[^\n]*http_route="/api/v1/camera_metadata/\{camID\}"[^\n]*\} 1$`, body)
		require.NotContains(t, body, "not-a-uuid")
	})
}

func TestAPIServerRunRejectsInvalidPort(t *testing.T) {
	server := NewAPIServer("127.0.0.1:65536", dbmocks.NewMockDB(t), storagemocks.NewMockImageStore(t))
	require.ErrorContains(t, server.Run(), "invalid port")
}
