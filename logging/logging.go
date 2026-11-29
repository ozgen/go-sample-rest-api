package logging

import (
	"fmt"
	"go-sample-rest-api/config"
	"os"
	"path/filepath"
	"runtime"

	"github.com/sirupsen/logrus"
)

var log = newLogger(config.Envs.LogLevel)

func newLogger(level string) *logrus.Logger {
	log := logrus.New()
	log.SetReportCaller(true)
	log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
		CallerPrettyfier: func(frame *runtime.Frame) (string, string) {
			return "", fmt.Sprintf("%s:%d", filepath.Base(frame.File), frame.Line)
		},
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
