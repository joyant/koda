package log

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/joyant/koda/util/xcolor"
)

type (
	Level = zapcore.Level
)

type Logger struct {
	logger       *zap.Logger
	lv           *zap.AtomicLevel
	config       *Config
	sugar        *zap.SugaredLogger
	lock         sync.RWMutex
	globalFields []Field
}

// IsDebugMode checks if the logger is in debug mode
func (l *Logger) IsDebugMode() bool {
	return l.config.Debug
}

// Debug logs a message at DebugLevel
func (l *Logger) Debug(msg string, fields ...Field) {
	if l.IsDebugMode() {
		msg = normalizeMessage(msg)
	}
	l.logger.Debug(msg, fields...)
}

// Debugw logs a message at DebugLevel with keys and values
func (l *Logger) Debugw(msg string, keysAndValues ...any) {
	if l.IsDebugMode() {
		msg = normalizeMessage(msg)
	}
	l.sugar.Debugw(msg, keysAndValues...)
}

// Debugf logs a message at DebugLevel with formatting
func (l *Logger) Debugf(template string, args ...any) {
	l.sugar.Debugw(sprintf(template, args...))
}

// Debugg logs a message at DebugLevel with global fields
func (l *Logger) Debugg(msg string, fields ...Field) {
	fields = append(fields, l.GetGlobalFields()...)
	l.Debug(msg, fields...)
}

// Info logs a message at InfoLevel
func (l *Logger) Info(msg string, fields ...Field) {
	if l.IsDebugMode() {
		msg = normalizeMessage(msg)
	}
	l.logger.Info(msg, fields...)
}

// Infow logs a message at InfoLevel with keys and values
func (l *Logger) Infow(msg string, keysAndValues ...any) {
	if l.IsDebugMode() {
		msg = normalizeMessage(msg)
	}
	l.sugar.Infow(msg, keysAndValues...)
}

// Infof logs a message at InfoLevel with formatting
func (l *Logger) Infof(template string, args ...any) {
	l.sugar.Infof(sprintf(template, args...))
}

// Infog logs a message at InfoLevel with global fields
func (l *Logger) Infog(msg string, fields ...Field) {
	fields = append(fields, l.GetGlobalFields()...)
	l.Info(msg, fields...)
}

// Warn logs a message at WarnLevel
func (l *Logger) Warn(msg string, fields ...Field) {
	if l.IsDebugMode() {
		msg = normalizeMessage(msg)
	}
	l.logger.Warn(msg, fields...)
}

// Warnw logs a message at WarnLevel with keys and values
func (l *Logger) Warnw(msg string, keysAndValues ...any) {
	if l.IsDebugMode() {
		msg = normalizeMessage(msg)
	}
	l.sugar.Warnw(msg, keysAndValues...)
}

// Warnf logs a message at WarnLevel with formatting
func (l *Logger) Warnf(template string, args ...any) {
	l.sugar.Warnf(sprintf(template, args...))
}

// Warng logs a message at WarnLevel with global fields
func (l *Logger) Warng(msg string, fields ...Field) {
	fields = append(fields, l.GetGlobalFields()...)
	l.Warn(msg, fields...)
}

// Error logs a message at ErrorLevel
func (l *Logger) Error(msg string, fields ...Field) {
	if l.IsDebugMode() {
		msg = normalizeMessage(msg)
	}
	l.logger.Error(msg, fields...)
}

// Errorw logs a message at ErrorLevel with keys and values
func (l *Logger) Errorw(msg string, keysAndValues ...any) {
	if l.IsDebugMode() {
		msg = normalizeMessage(msg)
	}
	l.sugar.Errorw(msg, keysAndValues...)
}

// Errorf logs a message at ErrorLevel with formatting
func (l *Logger) Errorf(template string, args ...any) {
	l.sugar.Errorf(sprintf(template, args...))
}

// Errorg logs a message at ErrorLevel with global fields
func (l *Logger) Errorg(msg string, fields ...Field) {
	fields = append(fields, l.GetGlobalFields()...)
	l.Error(msg, fields...)
}

// Panic logs a message at PanicLevel
func (l *Logger) Panic(msg string, fields ...Field) {
	if l.IsDebugMode() {
		panicDetail(msg, fields...)
		msg = normalizeMessage(msg)
	}
	l.logger.Panic(msg, fields...)
}

// Panicw logs a message at PanicLevel with keys and values
func (l *Logger) Panicw(msg string, keysAndValues ...any) {
	if l.IsDebugMode() {
		msg = normalizeMessage(msg)
	}
	l.sugar.Panicw(msg, keysAndValues...)
}

// Panicf logs a message at PanicLevel with formatting
func (l *Logger) Panicf(template string, args ...any) {
	l.sugar.Panicf(sprintf(template, args...))
}

// Panicg logs a message at PanicLevel with global fields
func (l *Logger) Panicg(msg string, fields ...Field) {
	fields = append(fields, l.GetGlobalFields()...)
	l.Panic(msg, fields...)
}

// DPanic ...
func (l *Logger) DPanic(msg string, fields ...Field) {
	if l.IsDebugMode() {
		panicDetail(msg, fields...)
		msg = normalizeMessage(msg)
	}
	l.logger.DPanic(msg, fields...)
}

// DPanicw ...
func (l *Logger) DPanicw(msg string, keysAndValues ...any) {
	if l.IsDebugMode() {
		msg = normalizeMessage(msg)
	}
	l.sugar.DPanicw(msg, keysAndValues...)
}

// DPanicf ...
func (l *Logger) DPanicf(template string, args ...any) {
	l.sugar.DPanicf(sprintf(template, args...))
}

// Fatal logs a message at FatalLevel
func (l *Logger) Fatal(msg string, fields ...Field) {
	if l.IsDebugMode() {
		msg = normalizeMessage(msg)
		panicDetail(msg, fields...)
		return
	}
	l.logger.Fatal(msg, fields...)
}

// Fatalw logs a message at FatalLevel with keys and values
func (l *Logger) Fatalw(msg string, keysAndValues ...any) {
	if l.IsDebugMode() {
		msg = normalizeMessage(msg)
	}
	l.sugar.Fatalw(msg, keysAndValues...)
}

// Fatalf logs a message at FatalLevel with formatting
func (l *Logger) Fatalf(template string, args ...any) {
	l.sugar.Fatalf(sprintf(template, args...))
}

// Fatalg logs a message at FatalLevel with global fields
func (l *Logger) Fatalg(msg string, fields ...Field) {
	fields = append(fields, l.GetGlobalFields()...)
	l.Fatal(msg, fields...)
}

// With ...
func (l *Logger) With(fields ...Field) *Logger {
	logger := l.logger.With(fields...)
	gFields := make([]Field, 0, len(l.globalFields))
	copy(gFields, l.globalFields)
	return &Logger{
		logger:       logger,
		lv:           l.lv,
		sugar:        logger.Sugar(),
		config:       l.config,
		lock:         sync.RWMutex{},
		globalFields: gFields,
	}
}

// WithCallerSkip returns a new logger with the given caller skip
func (l *Logger) WithCallerSkip(skip int) *Logger {
	logger := l.logger.WithOptions(zap.AddCallerSkip(skip))
	gFields := make([]Field, 0, len(l.globalFields))
	copy(gFields, l.globalFields)
	return &Logger{
		logger:       logger,
		lv:           l.lv,
		sugar:        logger.Sugar(),
		config:       l.config,
		lock:         sync.RWMutex{},
		globalFields: gFields,
	}
}

// AddGlobalFields adds global fields to the logger
func (l *Logger) AddGlobalFields(fields ...Field) *Logger {
	l.lock.Lock()
	defer l.lock.Unlock()
	l.globalFields = append(l.globalFields, fields...)
	return l
}

// SetGlobalFields sets global fields for the logger
func (l *Logger) SetGlobalFields(fields ...Field) {
	l.lock.Lock()
	defer l.lock.Unlock()
	l.globalFields = fields
}

// GetGlobalFields returns the global fields of the logger
func (l *Logger) GetGlobalFields() []Field {
	l.lock.RLock()
	defer l.lock.RUnlock()
	fields := make([]Field, len(l.globalFields))
	for i, item := range l.globalFields {
		fields[i] = item
	}
	return fields
}

// SetLevel sets the logging level
func (l *Logger) SetLevel(lv Level) {
	l.lv.SetLevel(lv)
}

// Desugar returns the underlying zap logger
func (l *Logger) Desugar() *zap.Logger {
	return l.logger
}

// Flush flushes the logs to disk
func (l *Logger) Flush() error {
	return l.logger.Sync()
}

func newRotate(config *Config) io.Writer {
	return zapcore.AddSync(&lumberjack.Logger{
		Filename:   filepath.Join(config.Dir, config.Name),
		MaxSize:    config.MaxSize / 1024 / 1024, // because in lumberjack will * megabyte
		MaxBackups: config.MaxBackup,
		MaxAge:     config.MaxAge,
	})
}

func newLogger(config *Config) *Logger {
	zapOptions := make([]zap.Option, 0)
	zapOptions = append(zapOptions, zap.AddStacktrace(zap.DPanicLevel))
	if config.AddCaller {
		zapOptions = append(zapOptions, zap.AddCaller(), zap.AddCallerSkip(config.CallerSkip))
	}

	var ws zapcore.WriteSyncer = os.Stdout
	if config.Discard {
		ws, _ = os.OpenFile(os.DevNull, os.O_APPEND|os.O_WRONLY, os.ModeAppend)
	} else if config.Debug {
		ws = os.Stdout
	} else {
		ws = zapcore.AddSync(newRotate(config))
	}

	lv := zap.NewAtomicLevelAt(zapcore.InfoLevel)
	if err := lv.UnmarshalText([]byte(config.Level)); err != nil {
		panic(err)
	}

	if !config.DisableSentry {
		var sentryLevel zapcore.Level = zapcore.ErrorLevel
		err := sentryLevel.UnmarshalText([]byte(config.SentryLevel))
		if err != nil {
			panic("sentry level not valid")
		}
		sentryCore := NewSentryCore(sentryLevel, config.SentryIgnoreErrors)
		zapOptions = append(zapOptions, zap.WrapCore(func(core zapcore.Core) zapcore.Core {
			return zapcore.NewTee(core, sentryCore)
		}))
	}

	encoderConfig := defaultZapConfig()
	if config.Debug {
		encoderConfig.EncodeLevel = debugEncodeLevel
	}
	if len(config.TimeEncoder) > 0 {
		var timeEncoder zapcore.TimeEncoder
		if err := timeEncoder.UnmarshalText([]byte(config.TimeEncoder)); err != nil {
			panic(err)
		}
		encoderConfig.EncodeTime = timeEncoder
	}
	core := zapcore.NewCore(
		func() zapcore.Encoder {
			if config.Debug {
				return zapcore.NewConsoleEncoder(*encoderConfig)
			}
			return zapcore.NewJSONEncoder(*encoderConfig)
		}(),
		ws,
		lv,
	)

	zapLogger := zap.New(
		core,
		zapOptions...,
	)

	return &Logger{
		logger:       zapLogger,
		lv:           &lv,
		config:       config,
		sugar:        zapLogger.Sugar(),
		globalFields: make([]Field, 0),
	}
}

func defaultZapConfig() *zapcore.EncoderConfig {
	return &zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stack",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     timeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
}

func debugEncodeLevel(lv zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	var colorize = xcolor.Red
	switch lv {
	case zapcore.DebugLevel:
		colorize = xcolor.Blue
	case zapcore.InfoLevel:
		colorize = xcolor.Green
	case zapcore.WarnLevel:
		colorize = xcolor.Yellow
	case zapcore.ErrorLevel, zap.PanicLevel, zap.DPanicLevel, zap.FatalLevel:
		colorize = xcolor.Red
	default:
	}
	enc.AppendString(colorize(lv.CapitalString()))
}

func panicDetail(msg string, fields ...Field) {
	enc := zapcore.NewMapObjectEncoder()
	for _, field := range fields {
		field.AddTo(enc)
	}

	// Console output
	fmt.Printf("%s: \n    %s: %s\n", xcolor.Red("panic"), xcolor.Red("msg"), msg)
	if _, file, line, ok := runtime.Caller(3); ok {
		fmt.Printf("    %s: %s:%d\n", xcolor.Red("loc"), file, line)
	}
	for key, val := range enc.Fields {
		fmt.Printf("    %s: %s\n", xcolor.Red(key), fmt.Sprintf("%+v", val))
	}
}

func timeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.UTC().Format("2006-01-02T15:04:05.000000Z"))
}

func normalizeMessage(msg string) string {
	return fmt.Sprintf("%-32s", msg)
}

func sprintf(template string, args ...any) string {
	msg := template
	if msg == "" && len(args) > 0 {
		msg = fmt.Sprint(args...)
	} else if msg != "" && len(args) > 0 {
		msg = fmt.Sprintf(template, args...)
	}
	return msg
}
