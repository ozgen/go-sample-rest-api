package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInitConfigDefaults(t *testing.T) {
	t.Chdir(t.TempDir())
	unsetEnv(t,
		"DB_USER", "DB_PASSWORD", "DB_NAME", "DB_HOST", "DB_PORT",
		"JWT_SECRET", "JWT_EXPIRATION_IN_SECONDS", "SERVER_PORT", "LOG_LEVEL",
		"AZURE_CONTAINER_NAME", "AZURE_STORAGE_ACCOUNT_NAME", "AZURE_CONTAINER_ACCESS_KEY",
	)

	require.Equal(t, Config{
		DBUser:                  "user",
		DBPassword:              "password",
		DBName:                  "app",
		DBHost:                  "localhost",
		DBPort:                  "5432",
		JWTSecret:               "not-so-secret-now-is-it?",
		JWTExpirationInSeconds:  604800,
		ServerPort:              "8080",
		LogLevel:                "info",
		AzureContainerName:      "test",
		AzureStorageAccountName: "test",
		AzureContainerAccessKey: "test",
	}, initConfig())
}

func TestInitConfigOverrides(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DB_USER", "app_user")
	t.Setenv("DB_PASSWORD", "test-password")
	t.Setenv("DB_NAME", "sample")
	t.Setenv("DB_HOST", "db.test")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("JWT_EXPIRATION_IN_SECONDS", "3600")
	t.Setenv("SERVER_PORT", "8085")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("AZURE_CONTAINER_NAME", "images")
	t.Setenv("AZURE_STORAGE_ACCOUNT_NAME", "testaccount")
	t.Setenv("AZURE_CONTAINER_ACCESS_KEY", "test-key")

	require.Equal(t, Config{
		DBUser:                  "app_user",
		DBPassword:              "test-password",
		DBName:                  "sample",
		DBHost:                  "db.test",
		DBPort:                  "5433",
		JWTSecret:               "test-secret",
		JWTExpirationInSeconds:  3600,
		ServerPort:              "8085",
		LogLevel:                "debug",
		AzureContainerName:      "images",
		AzureStorageAccountName: "testaccount",
		AzureContainerAccessKey: "test-key",
	}, initConfig())
}

func TestInitConfigInvalidJWTExpiration(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("JWT_EXPIRATION_IN_SECONDS", "invalid")

	require.Equal(t, int64(604800), initConfig().JWTExpirationInSeconds)
}

func TestInitConfigDotEnvPrecedence(t *testing.T) {
	t.Chdir(t.TempDir())
	unsetEnv(t, "DB_NAME")
	t.Setenv("SERVER_PORT", "9090")
	require.NoError(t, os.WriteFile(".env", []byte("DB_NAME=from_file\nSERVER_PORT=8088\n"), 0o600))

	cfg := initConfig()

	require.Equal(t, "from_file", cfg.DBName)
	require.Equal(t, "9090", cfg.ServerPort)
}

func unsetEnv(t *testing.T, keys ...string) {
	t.Helper()
	for _, key := range keys {
		t.Setenv(key, "")
		require.NoError(t, os.Unsetenv(key))
	}
}
