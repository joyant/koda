package xerror

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWebError(t *testing.T) {
	err := NewWebError(http.StatusBadRequest, "TestCode", "Test Message")

	assert.Equal(t, http.StatusBadRequest, err.StatusCode)
	assert.Equal(t, "TestCode", err.Code)
	assert.Equal(t, "Test Message", err.Message)
	assert.Equal(t, "TestCode - Test Message", err.Error())
}

func TestWebError_WithMessage(t *testing.T) {
	err := InvalidParameter.WithMessage("custom message")

	assert.Equal(t, http.StatusBadRequest, err.StatusCode)
	assert.Equal(t, "InvalidParameter", err.Code)
	assert.Equal(t, "custom message", err.Message)

	// Original error should remain unchanged
	assert.Equal(t, "", InvalidParameter.Message)
}

func TestWebError_WithInternalErr(t *testing.T) {
	internal := errors.New("db connection failed")
	err := DBError.WithInternalErr(internal)

	assert.Equal(t, http.StatusInternalServerError, err.StatusCode)
	assert.Equal(t, "DBError", err.Code)
	assert.Equal(t, internal, err.InternalErr)

	// Original error should remain unchanged
	assert.Nil(t, DBError.InternalErr)
}

func TestWebError_ExtraMeta(t *testing.T) {
	meta := map[string]string{"key": "value"}
	err := BizError.ExtraMeta(meta)

	assert.Equal(t, http.StatusBadRequest, err.StatusCode)
	assert.Equal(t, meta, err.Meta)

	// Original error should remain unchanged
	assert.Nil(t, BizError.Meta)
}
