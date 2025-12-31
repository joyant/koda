package xgorm

import (
	"context"
	"errors"
	"time"

	"github.com/joyant/koda/log"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// Logger implements gormlogger.Interface using koda/log
type Logger struct {
	LogLevel      gormlogger.LogLevel
	SlowThreshold time.Duration
}

// NewLogger creates a new koda-based gorm logger
func NewLogger(logLevel gormlogger.LogLevel, slowThreshold time.Duration) *Logger {
	return &Logger{
		LogLevel:      logLevel,
		SlowThreshold: slowThreshold,
	}
}

// LogMode sets the log level
func (l *Logger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	newLogger := *l
	newLogger.LogLevel = level
	return &newLogger
}

// Info logs info
func (l *Logger) Info(ctx context.Context, msg string, data ...any) {
	if l.LogLevel >= gormlogger.Info {
		log.Infof(msg, data...)
	}
}

// Warn logs warn
func (l *Logger) Warn(ctx context.Context, msg string, data ...any) {
	if l.LogLevel >= gormlogger.Warn {
		log.Warnf(msg, data...)
	}
}

// Error logs error
func (l *Logger) Error(ctx context.Context, msg string, data ...any) {
	if l.LogLevel >= gormlogger.Error {
		log.Errorf(msg, data...)
	}
}

// Trace logs sql trace
func (l *Logger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.LogLevel <= gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()

	fields := []log.Field{
		log.String("sql", sql),
		log.Int64("rows", rows),
		log.FieldCost(elapsed),
	}

	traceID := log.TraceIDFromContext(ctx)
	if traceID != "" {
		fields = append(fields, log.FieldTraceID(traceID))
	}

	switch {
	case err != nil && l.LogLevel >= gormlogger.Error && (!errors.Is(err, gorm.ErrRecordNotFound)):
		fields = append(fields, log.FieldErr(err))
		log.Error("gorm query error", fields...)
	case elapsed > l.SlowThreshold && l.SlowThreshold != 0 && l.LogLevel >= gormlogger.Warn:
		log.Warn("gorm slow query", fields...)
	case l.LogLevel == gormlogger.Info:
		log.Info("gorm query", fields...)
	}
}
