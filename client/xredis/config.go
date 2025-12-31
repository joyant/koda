package xredis

import (
	"time"

	"github.com/joyant/koda/config"
)

// Config holds the configuration for Redis
type Config struct {
	Addr         string        `yaml:"addr" json:"addr" toml:"addr"`
	Password     string        `yaml:"password" json:"password" toml:"password"`
	DB           int           `yaml:"db" json:"db" toml:"db"`
	PoolSize     int           `yaml:"pool_size" json:"pool_size" toml:"pool_size"`
	MinIdleConns int           `yaml:"min_idle_conns" json:"min_idle_conns" toml:"min_idle_conns"`
	IdleTimeout  time.Duration `yaml:"idle_timeout" json:"idle_timeout" toml:"idle_timeout"`
	DialTimeout  time.Duration `yaml:"dial_timeout" json:"dial_timeout" toml:"dial_timeout"`
	ReadTimeout  time.Duration `yaml:"read_timeout" json:"read_timeout" toml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout" json:"write_timeout" toml:"write_timeout"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		Addr:         "127.0.0.1:6379",
		DB:           0,
		PoolSize:     10,
		MinIdleConns: 5,
		IdleTimeout:  5 * time.Minute,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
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
