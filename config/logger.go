package config

import (
	"sync"

	"github.com/getsentry/sentry-go"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// StandardLogger enforces specific log message formats
type StandardLogger struct {
	*zap.SugaredLogger
}

var globalLogger *StandardLogger
var initLoggerOnce sync.Once

// NewLogger creates a new application logger
func NewLogger() *StandardLogger {
	config := zap.NewProductionConfig()
	if GetConfig().AppEnv == LOCAL {
		config = zap.NewDevelopmentConfig()
	}

	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.EncoderConfig.TimeKey = "time"
	config.EncoderConfig.FunctionKey = "function"
	config.EncoderConfig.MessageKey = "message"

	return &StandardLogger{SugaredLogger: zap.Must(config.Build()).Sugar()}
}

// GetLogger() create new logger instance if not its not exist
// and return it
func GetLogger() *StandardLogger {
	initLoggerOnce.Do(func() {
		globalLogger = NewLogger()
	})
	return globalLogger
}

// Wrapper to return our logger with set fields
func (l *StandardLogger) With(args ...interface{}) *StandardLogger {
	return &StandardLogger{
		l.SugaredLogger.With(args...),
	}
}

func (l *StandardLogger) SentryError(msg string, err error, keysAndValues ...interface{}) {
	hub := sentry.CurrentHub()
	scope := hub.Scope()

	scope.SetTag("error", err.Error())

	isKey := true
	currentKey := ""
	for _, item := range keysAndValues {
		if isKey {
			currentKey = item.(string)
		} else {
			scope.SetExtra(currentKey, item)
		}
		isKey = !isKey
	}

	client := hub.Client()
	client.CaptureException(err, &sentry.EventHint{OriginalException: err}, scope)

	keysAndValues = append(keysAndValues, "error", err)
	l.Errorw(msg, keysAndValues...)
}
