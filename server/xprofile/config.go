package xprofile

import (
	"fmt"

	"github.com/joyant/koda/config"
	"github.com/joyant/koda/log"
	"github.com/joyant/koda/server"
)

type Config struct {
	Host string `yaml:"host" json:"host" toml:"host"`
	// port
	Port uint `yaml:"port" json:"port" toml:"port"`
	// network
	Network string `yaml:"network" json:"network" toml:"network"`
}

func FromConfig(key string) *Config {
	var conf = DefaultConfig()
	if err := config.DeepGet(key).Scan(conf); err != nil {
		log.Panic("profile server parse config panic", log.FieldErr(err), log.FieldKey(key), log.FieldValueAny(conf))
	}
	return conf
}

func DefaultConfig() *Config {
	return &Config{
		Host:    "127.0.0.1",
		Network: "tcp",
		Port:    9002,
	}
}

func (config *Config) Build() server.Server {
	return newServer(config)
}

// Address ...
func (config *Config) Address() string {
	return fmt.Sprintf("%s:%d", config.Host, config.Port)
}
