package constant

import "errors"

const (
	ErrKindListenErr = "listen err"
)

var ErrServiceOverloaded = errors.New("service overloaded")
