package xstring

import (
	"reflect"
	"runtime"
)

// FunctionName ...
func FunctionName(i any) string {
	return runtime.FuncForPC(reflect.ValueOf(i).Pointer()).Name()
}
