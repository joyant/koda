package xgin

import (
	"fmt"

	"github.com/gin-gonic/gin"

	conf "github.com/joyant/koda/config"
	"github.com/joyant/koda/server"
)

const ServerName = "server.gin"

type Config struct {
	// host
	Host string `yaml:"host" json:"host" toml:"host"`
	// port
	Port uint `yaml:"port" json:"port" toml:"port"`
	// mode
	Mode string `yaml:"mode" json:"mode" toml:"mode"`

	// disableMetrics
	DisableMetrics bool `yaml:"disable_metrics" json:"disable_metrics" toml:"disable_metrics"`

	// slow query threshold (millisecond)
	SlowQueryThresholdInMilli uint64 `yaml:"slow_query_threshold" json:"slow_query_threshold" toml:"slow_query_threshold"`

	// disable tracing
	DisableTracing bool `yaml:"disable_tracing" json:"disable_tracing" toml:"disable_tracing"`

	//GracefulShutdownTimeout(second)
	ShutdownTimeout int `yaml:"shutdown_timeout" json:"shutdown_timeout" toml:"shutdown_timeout"`

	// disable access log
	DisableAccessLog bool `yaml:"disable_access" json:"disable_access" toml:"disable_access"`

	// HTTP request handling timeout (second)
	RequestTimeout int `yaml:"request_timeout" json:"request_timeout" toml:"request_timeout"`

	// HTTP read timeout (second)
	ReadTimeout int `yaml:"read_timeout" json:"read_timeout" toml:"read_timeout"`

	// HTTP write timeout (second)
	WriteTimeout int `yaml:"write_timeout" json:"write_timeout" toml:"write_timeout"`
}

type URLRules struct {
	Pattern string `yaml:"pattern" json:"pattern" toml:"pattern"`
	Replace string `yaml:"replace" json:"replace" toml:"replace"`
}

func (config *Config) Build() server.Server {
	return newServer(config)
}

func (config *Config) BuildServer() *Server {
	return newServer(config)
}

// Address returns the server address
func (config *Config) Address() string {
	return fmt.Sprintf("%s:%d", config.Host, config.Port)
}

func DefaultConfig() *Config {
	return &Config{
		Host:            "",
		Port:            8080,
		Mode:            gin.ReleaseMode,
		ShutdownTimeout: 30,
	}
}

func FromConfig(key string) *Config {
	var config = DefaultConfig()
	if err := conf.DeepGet(key).Scan(&config); err != nil {
		panic(err)
	}

	return config
}
