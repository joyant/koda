package xmysql

import (
	"fmt"
	"time"

	"github.com/joyant/koda/config"
)

// Config holds the configuration for MySQL
type Config struct {
	Host            string        `yaml:"host" json:"host" toml:"host"`
	Port            int           `yaml:"port" json:"port" toml:"port"`
	Username        string        `yaml:"username" json:"username" toml:"username"`
	Password        string        `yaml:"password" json:"password" toml:"password"`
	Database        string        `yaml:"database" json:"database" toml:"database"`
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
		Port:            3306,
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
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.Username,
		c.Password,
		c.Host,
		c.Port,
		c.Database,
	)
}
