package logging

import (
	"bytes"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewLoggerLevel(t *testing.T) {
	tests := []struct {
		level string
		want  logrus.Level
	}{
		{"INFO", logrus.InfoLevel},
		{"debug", logrus.DebugLevel},
		{"warn", logrus.WarnLevel},
		{"error", logrus.ErrorLevel},
		{"invalid", logrus.InfoLevel},
	}
	for _, test := range tests {
		t.Run(test.level, func(t *testing.T) {
			require.Equal(t, test.want, newLogger(test.level).GetLevel())
		})
	}
}

func TestLoggerReportsCaller(t *testing.T) {
	var output bytes.Buffer
	logger := newLogger("info")
	logger.SetOutput(&output)
	entry := logger.WithField("operation", "test")

	_, file, line, ok := runtime.Caller(0)
	entry.Info("caller is included")

	require.True(t, ok)
	require.Contains(t, output.String(), fmt.Sprintf("file=%q", fmt.Sprintf("%s:%d", filepath.Base(file), line+1)))
	require.Contains(t, output.String(), "operation=test")
}
