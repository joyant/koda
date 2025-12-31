package xgrpc

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	assert.Equal(t, "tcp", config.Network)
	assert.Equal(t, "", config.Host)
	assert.Equal(t, uint(8080), config.Port)
	assert.Equal(t, int64(1000), config.SlowQueryThresholdInMilli)
	assert.Equal(t, 4*1024*1024, config.MaxSendMsgSize)
	assert.Equal(t, 4*1024*1024, config.MaxRecvMsgSize)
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
