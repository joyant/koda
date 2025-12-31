package log

import (
	"context"
	"math"
	"time"

	"github.com/opentracing/opentracing-go"
	"github.com/uber/jaeger-client-go"
	"go.uber.org/zap/zapcore"
)

type contextKey struct{}

var activeLogKey = contextKey{}

type CustomLogger struct {
	logger *Logger
	ctx    context.Context
}

func ParseFields(fields ...Field) map[string]any {
	m := make(map[string]any)
	for _, field := range fields {
		key, val := ParseField(field)
		if val != nil { // if the field Type is zapcore.SkipType, skip it
			m[key] = val
		}
	}
	return m
}

func ParseField(f Field) (key string, val any) {
	key = f.Key
	switch f.Type {
	case zapcore.ArrayMarshalerType:
		val = f.Interface.(zapcore.ArrayMarshaler)
	case zapcore.ObjectMarshalerType:
		val = f.Interface.(zapcore.ObjectMarshaler)
	// case zapcore.InlineMarshalerType:
	// 	val = f.Interface.(ObjectMarshaler).MarshalLogObject(enc)
	case zapcore.BinaryType:
		val = f.Interface.([]byte)
	case zapcore.BoolType:
		val = f.Integer == 1
	case zapcore.ByteStringType:
		val = f.Interface.([]byte)
	case zapcore.Complex128Type:
		val = f.Interface.(complex128)
	case zapcore.Complex64Type:
		val = f.Interface.(complex64)
	case zapcore.DurationType:
		val = time.Duration(f.Integer)
	case zapcore.Float64Type:
		val = math.Float64frombits(uint64(f.Integer))
	case zapcore.Float32Type:
		val = math.Float32frombits(uint32(f.Integer))
	case zapcore.Int64Type:
		val = f.Integer
	case zapcore.Int32Type:
		val = int32(f.Integer)
	case zapcore.Int16Type:
		val = int16(f.Integer)
	case zapcore.Int8Type:
		val = int8(f.Integer)
	case zapcore.StringType:
		val = f.String
	case zapcore.TimeType:
		if f.Interface != nil {
			val = time.Unix(0, f.Integer).In(f.Interface.(*time.Location))
		} else {
			// Fall back to UTC if location is nil.
			val = time.Unix(0, f.Integer)
		}
	case zapcore.TimeFullType:
		val = f.Interface.(time.Time)
	case zapcore.Uint64Type:
		val = uint64(f.Integer)
	case zapcore.Uint32Type:
		val = uint32(f.Integer)
	case zapcore.Uint16Type:
		val = uint16(f.Integer)
	case zapcore.Uint8Type:
		val = uint8(f.Integer)
	case zapcore.UintptrType:
		val = uintptr(f.Integer)
	case zapcore.ReflectType:
		val = f.Interface
	// case zapcore.NamespaceType:
	// 	enc.OpenNamespace(f.Key)
	// case zapcore.StringerType:
	// 	err = encodeStringer(f.Key, f.Interface, enc)
	case zapcore.ErrorType:
		val = f.Interface.(error)
	case zapcore.SkipType:
		break
	default:
		val = f.Interface
	}
	return
}

/**
 * Deprecated: Use NewTracingLog instead.
 */
func NewTracingLogFromContext(ctx context.Context) *CustomLogger {
	var tracingId string
	span := opentracing.SpanFromContext(ctx)
	if span != nil {
		if spanInstance, ok := span.(*jaeger.Span); ok {
			tracingId = spanInstance.String()
		}
	}

	return &CustomLogger{
		logger: DefaultLogger.With(String("traceID", tracingId)),
		ctx:    ctx,
	}
}

func NewTracingLog(ctx context.Context) *Logger {
	var tracingId string
	span := opentracing.SpanFromContext(ctx)
	if span != nil {
		if spanInstance, ok := span.(*jaeger.Span); ok {
			tracingId = spanInstance.String()
		}
	}

	traceField := FieldTraceID(tracingId)
	return DefaultLogger.With(traceField)
}

func ContextWithLog(ctx context.Context, l *Logger) context.Context {
	if l == nil {
		return ctx
	}
	return context.WithValue(ctx, activeLogKey, l)
}

func LogFromContext(ctx context.Context) *Logger {
	val := ctx.Value(activeLogKey)
	if l, ok := val.(*Logger); ok {
		return l
	}
	return DefaultLogger
}

func NewCustomLogWithContext(ctx context.Context, fields ...Field) *CustomLogger {
	return &CustomLogger{
		logger: DefaultLogger.With(fields...),
		ctx:    ctx,
	}
}

// Info ...
func (l *CustomLogger) Info(msg string, fields ...Field) {
	l.logger.Info(msg, fields...)
}

// Debug ...
func (l *CustomLogger) Debug(msg string, fields ...Field) {
	l.logger.Debug(msg, fields...)
}

// Warn ...
func (l *CustomLogger) Warn(msg string, fields ...Field) {
	l.logger.Warn(msg, fields...)
}

// Error ...
func (l *CustomLogger) Error(msg string, fields ...Field) {
	l.logger.Error(msg, fields...)
}

// Panic ...
func (l *CustomLogger) Panic(msg string, fields ...Field) {
	l.logger.Panic(msg, fields...)
}

// DPanic ...
func (l *CustomLogger) DPanic(msg string, fields ...Field) {
	l.logger.DPanic(msg, fields...)
}

// Fatal ...
func (l *CustomLogger) Fatal(msg string, fields ...Field) {
	l.logger.Fatal(msg, fields...)
}

// Debugw ...
func (l *CustomLogger) Debugw(msg string, keysAndValues ...any) {
	l.logger.Debugw(msg, keysAndValues...)
}

// Infow ...
func (l *CustomLogger) Infow(msg string, keysAndValues ...any) {
	l.logger.Infow(msg, keysAndValues...)
}

// Warnw ...
func (l *CustomLogger) Warnw(msg string, keysAndValues ...any) {
	l.logger.Warnw(msg, keysAndValues...)
}

// Errorw ...
func (l *CustomLogger) Errorw(msg string, keysAndValues ...any) {
	l.logger.Errorw(msg, keysAndValues...)
}

// Panicw ...
func (l *CustomLogger) Panicw(msg string, keysAndValues ...any) {
	l.logger.Panicw(msg, keysAndValues...)
}

// DPanicw ...
func (l *CustomLogger) DPanicw(msg string, keysAndValues ...any) {
	l.logger.DPanicw(msg, keysAndValues...)
}

// Fatalw ...
func (l *CustomLogger) Fatalw(msg string, keysAndValues ...any) {
	l.logger.Fatalw(msg, keysAndValues...)
}

// Debugf ...
func (l *CustomLogger) Debugf(msg string, args ...any) {
	l.logger.Debugf(msg, args...)
}

// Infof ...
func (l *CustomLogger) Infof(msg string, args ...any) {
	l.logger.Infof(msg, args...)
}

// Warnf ...
func (l *CustomLogger) Warnf(msg string, args ...any) {
	l.logger.Warnf(msg, args...)
}

// Errorf ...
func (l *CustomLogger) Errorf(msg string, args ...any) {
	l.logger.Errorf(msg, args...)
}

// Panicf ...
func (l *CustomLogger) Panicf(msg string, args ...any) {
	l.logger.Panicf(msg, args...)
}

// DPanicf ...
func (l *CustomLogger) DPanicf(msg string, args ...any) {
	l.logger.DPanicf(msg, args...)
}

// Fatalf ...
func (l *CustomLogger) Fatalf(msg string, args ...any) {
	l.logger.Fatalf(msg, args...)
}

// With ...
func (l *CustomLogger) With(fields ...Field) *Logger {
	return l.logger.With(fields...)
}
