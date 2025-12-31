package log

import (
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type (
	Field = zap.Field
)

var (
	// String ...
	String = zap.String
	// Any ...
	Any = zap.Any
	// Int64 ...
	Int64 = zap.Int64
	// Int ...
	Int = zap.Int
	// Int32 ...
	Int32 = zap.Int32
	// Uint ...
	Uint = zap.Uint
	//uint64
	Uint64 = zap.Uint64
	//uint32
	Uint32 = zap.Uint32
	// float32
	Float32 = zap.Float32
	// float64
	Float64 = zap.Float64
	//bool
	Bool = zap.Bool
	// Duration ...
	Duration = zap.Duration
	// Object ...
	Object = zap.Object
	// Namespace ...
	Namespace = zap.Namespace
	// Reflect ...
	Reflect = zap.Reflect
	// Skip ...
	Skip = zap.Skip()
	// ByteString ...
	ByteString = zap.ByteString
	// Time
	Time = zap.Time
)

// FieldMod returns a field with the key "mod" and the value with spaces replaced by dots
func FieldMod(value string) Field {
	value = strings.Replace(value, " ", ".", -1)
	return String("mod", value)
}

// FieldName ...
func FieldName(value string) Field {
	return String("name", value)
}

// traceID
func FieldTraceID(traceID string) Field {
	return String("traceID", traceID)
}

// FieldAddr
// Dependent instance name.
// For example, in mysql "dsn = root:juno@tcp(127.0.0.1:3306)/juno?charset=utf8", addr is "127.0.0.1:3306"
func FieldAddr(value string) Field {
	return String("addr", value)
}

// FieldAddrAny ...
func FieldAddrAny(value any) Field {
	return Any("addr", value)
}

// FieldType ...
func FieldType(value string) Field {
	return String("type", value)
}

// FieldCode ...
func FieldCode(value int32) Field {
	return Int32("code", value)
}

// FieldKey ...
func FieldKey(value string) Field {
	return String("key", value)
}

// FieldKeyAny ...
// Cost time
func FieldKeyAny(value any) Field {
	return Any("key", value)
}

// FieldValue ...
func FieldValue(value string) Field {
	return String("value", value)
}

// FieldValueAny ...
func FieldValueAny(value any) Field {
	return Any("value", value)
}

// FieldErr ...
func FieldErr(err error) Field {
	return zap.Error(err)
}

// FieldStringErr ...
func FieldStringErr(err string) Field {
	return String("err", err)
}

// FieldErrKind ...
func FieldErrKind(value string) Field {
	return String("err_kind", value)
}

// FieldStack ...
func FieldStack(value []byte) Field {
	return ByteString("stack", value)
}

// FieldMethod ...
func FieldMethod(value string) Field {
	return String("method", value)
}

// FieldEvent ...
func FieldEvent(value string) Field {
	return String("event", value)
}

// FieldAlert ...
func FieldAlert() Field {
	return String("alert", "alert")
}

func FieldNoAlert() Field {
	return String("alert", "no_alert")
}

func FieldCost(value time.Duration) Field {
	return String("cost", fmt.Sprintf("%.3f", float64(value.Round(time.Microsecond))/float64(time.Millisecond)))
}

func StringSlice(key string, val []string) Field {
	return Field{Key: key, Type: zapcore.StringType, String: strings.Join(val, ",")}
}
