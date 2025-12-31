package xpostgres

import (
	"fmt"
	"time"

	"github.com/joyant/koda/config"
)

// Config holds the configuration for PostgreSQL
type Config struct {
	Host            string        `yaml:"host" json:"host" toml:"host"`
	Port            int           `yaml:"port" json:"port" toml:"port"`
	Username        string        `yaml:"username" json:"username" toml:"username"`
	Password        string        `yaml:"password" json:"password" toml:"password"`
	Database        string        `yaml:"database" json:"database" toml:"database"`
	SslMode         string        `yaml:"ssl_mode" json:"ssl_mode" toml:"ssl_mode"`
	TimeZone        string        `yaml:"time_zone" json:"time_zone" toml:"time_zone"`
	MaxIdleConns    int           `yaml:"max_idle_conns" json:"max_idle_conns" toml:"max_idle_conns"`
	MaxOpenConns    int           `yaml:"max_open_conns" json:"max_open_conns" toml:"max_open_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" json:"conn_max_lifetime" toml:"conn_max_lifetime"`
	LogMode         bool          `yaml:"log_mode" json:"log_mode" toml:"log_mode"`
	SlowThreshold   time.Duration `yaml:"slow_threshold" json:"slow_threshold" toml:"slow_threshold"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		Host:            "127.0.0.1",
		Port:            5432,
		SslMode:         "disable",
		TimeZone:        "Asia/Shanghai",
		MaxIdleConns:    10,
		MaxOpenConns:    100,
		ConnMaxLifetime: time.Hour,
		LogMode:         false,
		SlowThreshold:   200 * time.Millisecond,
	}
}

// FromConfig loads configuration from the given key
func FromConfig(key string) *Config {
	conf := DefaultConfig()
	if err := config.DeepGet(key).Scan(conf); err != nil {
		panic(err)
	}
	return conf
}

// DSN returns the Data Source Name
func (c *Config) DSN() string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=%s",
		c.Host,
		c.Username,
		c.Password,
		c.Database,
		c.Port,
		c.SslMode,
		c.TimeZone,
	)
}
