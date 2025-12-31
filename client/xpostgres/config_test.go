package xpostgres

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	assert.Equal(t, "127.0.0.1", config.Host)
	assert.Equal(t, 5432, config.Port)
	assert.Equal(t, 10, config.MaxIdleConns)
	assert.Equal(t, 100, config.MaxOpenConns)
	assert.Equal(t, time.Hour, config.ConnMaxLifetime)
}

func TestConfig_DSN(t *testing.T) {
	config := &Config{
		Host:     "localhost",
		Port:     5432,
		Username: "postgres",
		Password: "password",
		Database: "test_db",
		SslMode:  "disable",
		TimeZone: "UTC",
	}
	expected := "host=localhost user=postgres password=password dbname=test_db port=5432 sslmode=disable TimeZone=UTC"
	assert.Equal(t, expected, config.DSN())
}
