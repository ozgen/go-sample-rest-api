package logging

import (
	"go-sample-rest-api/config"
	"os"

	"github.com/sirupsen/logrus"
)

var log = newLogger(config.Envs.LogLevel)

func newLogger(level string) *logrus.Logger {
	log := logrus.New()
	log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	log.SetOutput(os.Stdout)
	parsed, err := logrus.ParseLevel(level)
	if err != nil {
		parsed = logrus.InfoLevel
	}
	log.SetLevel(parsed)
	return log
}

// GetLogger provides a global logger instance
func GetLogger() *logrus.Logger {
	return log
}
