package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var zapLogger *zap.Logger
var sugar *zap.SugaredLogger

// InitZap initializes the Zap logger with production or development configuration
func InitZap(development bool) error {
	var err error
	var config zap.Config

	if development {
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		config = zap.NewProductionConfig()
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	}

	// Set output paths
	config.OutputPaths = []string{"stdout"}
	config.ErrorOutputPaths = []string{"stderr"}

	// Build logger
	zapLogger, err = config.Build(
		zap.AddCallerSkip(1),
		zap.AddStacktrace(zapcore.ErrorLevel),
	)
	if err != nil {
		return err
	}

	sugar = zapLogger.Sugar()
	return nil
}

// GetZapLogger returns the global Zap logger instance
func GetZapLogger() *zap.Logger {
	if zapLogger == nil {
		// Fallback to development config if not initialized
		_ = InitZap(os.Getenv("APP_ENV") != "production")
	}
	return zapLogger
}

// GetSugar returns the sugared logger for easier usage
func GetSugar() *zap.SugaredLogger {
	if sugar == nil {
		GetZapLogger()
	}
	return sugar
}

// Sync flushes any buffered log entries (call this before application exit)
func Sync() error {
	if zapLogger != nil {
		return zapLogger.Sync()
	}
	return nil
}

// ZapDebug logs a debug message using Zap
func ZapDebug(msg string, fields ...zap.Field) {
	GetZapLogger().Debug(msg, fields...)
}

// ZapInfo logs an info message using Zap
func ZapInfo(msg string, fields ...zap.Field) {
	GetZapLogger().Info(msg, fields...)
}

// ZapWarn logs a warning message using Zap
func ZapWarn(msg string, fields ...zap.Field) {
	GetZapLogger().Warn(msg, fields...)
}

// ZapError logs an error message using Zap
func ZapError(msg string, fields ...zap.Field) {
	GetZapLogger().Error(msg, fields...)
}

// ZapFatal logs a fatal message and exits using Zap
func ZapFatal(msg string, fields ...zap.Field) {
	GetZapLogger().Fatal(msg, fields...)
}

// ZapAudit logs an audit event for financial operations using Zap
func ZapAudit(action, userID string, fields ...zap.Field) {
	allFields := append([]zap.Field{
		zap.Bool("audit", true),
		zap.String("action", action),
		zap.String("user_id", userID),
	}, fields...)
	GetZapLogger().Info("AUDIT: "+action, allFields...)
}

// Structured logging helpers with sugared logger
// These are more convenient for simple logging with key-value pairs

// Debugf logs a debug message with formatting
func Debugf(template string, args ...interface{}) {
	GetSugar().Debugf(template, args...)
}

// Infof logs an info message with formatting
func Infof(template string, args ...interface{}) {
	GetSugar().Infof(template, args...)
}

// Warnf logs a warning message with formatting
func Warnf(template string, args ...interface{}) {
	GetSugar().Warnf(template, args...)
}

// Errorf logs an error message with formatting
func Errorf(template string, args ...interface{}) {
	GetSugar().Errorf(template, args...)
}

// Debugw logs a debug message with key-value pairs
func Debugw(msg string, keysAndValues ...interface{}) {
	GetSugar().Debugw(msg, keysAndValues...)
}

// Infow logs an info message with key-value pairs
func Infow(msg string, keysAndValues ...interface{}) {
	GetSugar().Infow(msg, keysAndValues...)
}

// Warnw logs a warning message with key-value pairs
func Warnw(msg string, keysAndValues ...interface{}) {
	GetSugar().Warnw(msg, keysAndValues...)
}

// Errorw logs an error message with key-value pairs
func Errorw(msg string, keysAndValues ...interface{}) {
	GetSugar().Errorw(msg, keysAndValues...)
}
