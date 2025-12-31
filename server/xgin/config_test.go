package xgin

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	assert.Equal(t, "", config.Host)
	assert.Equal(t, uint(8080), config.Port)
	assert.Equal(t, gin.ReleaseMode, config.Mode)
	assert.Equal(t, 30, config.ShutdownTimeout)
}

func TestConfig_Address(t *testing.T) {
	config := &Config{
		Host: "127.0.0.1",
		Port: 9090,
	}
	assert.Equal(t, "127.0.0.1:9090", config.Address())

	config = &Config{
		Host: "",
		Port: 8080,
	}
	assert.Equal(t, ":8080", config.Address())
}
