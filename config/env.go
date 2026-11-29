package config

import (
	"go-sample-rest-api/utils"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUser                  string
	DBPassword              string
	DBName                  string
	DBHost                  string
	DBPort                  string
	JWTSecret               string
	JWTExpirationInSeconds  int64
	ServerPort              string
	LogLevel                string
	AzureContainerName      string
	AzureStorageAccountName string
	AzureContainerAccessKey string
}

var Envs = initConfig()

func initConfig() Config {
	// load env variables
	godotenv.Load()

	return Config{
		DBUser:                  utils.GetEnv("DB_USER", "user"),
		DBPassword:              utils.GetEnv("DB_PASSWORD", "password"),
		DBName:                  utils.GetEnv("DB_NAME", "app"),
		DBHost:                  utils.GetEnv("DB_HOST", "localhost"),
		DBPort:                  utils.GetEnv("DB_PORT", "5432"),
		JWTSecret:               utils.GetEnv("JWT_SECRET", "not-so-secret-now-is-it?"),
		JWTExpirationInSeconds:  utils.GetEnvAsInt("JWT_EXPIRATION_IN_SECONDS", 3600*24*7),
		ServerPort:              utils.GetEnv("SERVER_PORT", "8080"),
		LogLevel:                utils.GetEnv("LOG_LEVEL", "info"),
		AzureContainerName:      utils.GetEnv("AZURE_CONTAINER_NAME", "test"),
		AzureStorageAccountName: utils.GetEnv("AZURE_STORAGE_ACCOUNT_NAME", "test"),
		AzureContainerAccessKey: utils.GetEnv("AZURE_CONTAINER_ACCESS_KEY", "test"),
	}
}
