package xerror

import (
	"fmt"
	"net/http"
)

// WebError represents a web error with status code, error code, message, trace ID, meta data and internal error.
type WebError struct {
	StatusCode  int    `json:"-"`
	Code        string `json:"code"`
	Message     string `json:"msg"`
	TraceID     string `json:"trace,omitempty"`
	Meta        any    `json:"meta,omitempty"` // Extra information
	InternalErr error  `json:"-"`              // Internal detailed error info, not exposed
}

// Error returns the string representation of the error.
func (e *WebError) Error() string {
	errOut := fmt.Sprintf("%s", e.Code)
	if e.Message != "" {
		errOut += " - " + e.Message
	}
	return errOut
}

// WithMessage returns a new WebError with the given message.
func (e *WebError) WithMessage(msg string) *WebError {
	newErr := NewWebError(e.StatusCode, e.Code, msg)
	return newErr
}

// WithInternalErr returns a new WebError with the given internal error.
func (e *WebError) WithInternalErr(err error) *WebError {
	newErr := NewWebError(e.StatusCode, e.Code, e.Message)
	newErr.InternalErr = err
	return newErr
}

// ExtraMeta returns a new WebError with the given meta data.
func (e *WebError) ExtraMeta(meta any) *WebError {
	result := *e // meta info is instance level, need to generate a new object to avoid concurrency risk
	result.Meta = meta
	return &result
}

// NewWebError creates a new WebError.
func NewWebError(statusCode int, code string, message string) *WebError {
	return &WebError{
		StatusCode: statusCode,
		Code:       code,
		Message:    message,
	}
}

var (
	// Common error codes

	// InvalidParameter indicates that the parameter is invalid (400).
	InvalidParameter = NewWebError(http.StatusBadRequest, "InvalidParameter", "")
	// UnAuthorized indicates that the request is unauthorized (401).
	UnAuthorized = NewWebError(http.StatusUnauthorized, "UnAuthorized", "")
	// AccessDenied indicates that access is denied (403).
	AccessDenied = NewWebError(http.StatusForbidden, "AccessDenied", "")
	// NotFound indicates that the resource is not found (404).
	NotFound = NewWebError(http.StatusNotFound, "Not Found", "")
	// MethodNotAllowed indicates that the method is not allowed (405).
	MethodNotAllowed = NewWebError(http.StatusMethodNotAllowed, "MethodNotAllowed", "")
	// RequestTimeout indicates that the request timed out (408).
	RequestTimeout = NewWebError(http.StatusRequestTimeout, "RequestTimeout", "")
	// Conflict indicates that there is a conflict (409).
	Conflict = NewWebError(http.StatusConflict, "Conflict", "")
	// PayloadTooLarge indicates that the payload is too large (413).
	PayloadTooLarge = NewWebError(http.StatusRequestEntityTooLarge, "PayloadTooLarge", "")
	// UnsupportedMediaType indicates that the media type is unsupported (415).
	UnsupportedMediaType = NewWebError(http.StatusUnsupportedMediaType, "UnsupportedMediaType", "")

	// TooManyRequestError indicates that there are too many requests (429).
	TooManyRequestError = NewWebError(http.StatusTooManyRequests, "TooManyRequest", "")

	// InternalError indicates an internal server error (500).
	InternalError = NewWebError(http.StatusInternalServerError, "InternalError", "")
	// NotImplemented indicates that the functionality is not implemented (501).
	NotImplemented = NewWebError(http.StatusNotImplemented, "NotImplemented", "")
	// BadGateway indicates a bad gateway error (502).
	BadGateway = NewWebError(http.StatusBadGateway, "BadGateway", "")
	// ServiceUnavailable indicates that the service is unavailable (503).
	ServiceUnavailable = NewWebError(http.StatusServiceUnavailable, "ServiceUnavailable", "")
	// GatewayTimeout indicates a gateway timeout error (504).
	GatewayTimeout = NewWebError(http.StatusGatewayTimeout, "GatewayTimeout", "")

	// Specific internal errors (usually 500)

	// DBError indicates a database error.
	DBError = NewWebError(http.StatusInternalServerError, "DBError", "")

	// BizError indicates a general business error (400).
	BizError = NewWebError(http.StatusBadRequest, "BizError", "")
)
