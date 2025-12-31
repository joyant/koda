package xgrpc

import (
	"fmt"

	cfg "github.com/joyant/koda/config"
	"github.com/joyant/koda/server"
)

type Config struct {
	// host
	Network string `yaml:"network" json:"network" toml:"network"`

	// host
	Host string `yaml:"host" json:"host" toml:"host"`
	// port
	Port uint `yaml:"port" json:"port" toml:"port"`

	// disableMetrics
	DisableMetrics bool `yaml:"disable_metrics" json:"disable_metrics" toml:"disable_metrics"`

	//Disable tracing
	DisableTracing bool `yaml:"disable_tracing" json:"disable_tracing" toml:"disable_tracing"`

	// disable access log
	DisableAccessLog bool `yaml:"disable_access" json:"disable_access" toml:"disable_access"`

	// slow query threshold (millisecond)
	SlowQueryThresholdInMilli int64 `yaml:"slow_query_threshold" json:"slow_query_threshold" toml:"slow_query_threshold"`

	// max recv msg size
	MaxSendMsgSize int `yaml:"max_send_msg_size" json:"max_send_msg_size" toml:"max_send_msg_size"`

	// max recv msg size
	MaxRecvMsgSize int `yaml:"max_recv_msg_size" json:"max_recv_msg_size" toml:"max_recv_msg_size"`

	// flow control related, flow control window size
	InitialWindowSize     int32 `yaml:"initial_window_size" json:"initial_window_size" toml:"initial_window_size"`                // stream level
	InitialConnWindowSize int32 `yaml:"initial_conn_window_size" json:"initial_conn_window_size" toml:"initial_conn_window_size"` // conn level
}

func (config *Config) Build() server.Server {
	return newServer(config)
}

func (config *Config) BuildServer(opts ...ServerOption) *Server {
	return newServer(config, opts...)
}

// Address returns the server address
func (config *Config) Address() string {
	return fmt.Sprintf("%s:%d", config.Host, config.Port)
}

func DefaultConfig() *Config {
	return &Config{
		Network:                   "tcp",
		Host:                      "",
		Port:                      8080,
		SlowQueryThresholdInMilli: 1000,
		MaxSendMsgSize:            4 * 1024 * 1024,
		MaxRecvMsgSize:            4 * 1024 * 1024,
		InitialWindowSize:         4 * 1024 * 1024,
		InitialConnWindowSize:     4 * 1024 * 1024,
	}
}

func FromConfig(key string) *Config {
	var config = DefaultConfig()
	if err := cfg.DeepGet(key).Scan(&config); err != nil {
		panic(err)
	}
	return config
}
