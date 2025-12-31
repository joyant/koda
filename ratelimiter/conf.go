package ratelimiter

import (
	"fmt"

	"github.com/joyant/koda/config"
)

type Config struct {
	ID        string   `json:"id" yaml:"id"`               // unique id
	Enable    bool     `json:"enable" yaml:"enable"`       // enable or disable
	Threshold int      `json:"threshold" yaml:"threshold"` // quantity
	Duration  Duration `json:"duration" yaml:"duration"`   // time window
}

func LoadFromConfig() ([]Config, error) {
	var confs []Config
	err := config.DeepGet("ratelimiter.limiters").Scan(&confs)
	if err != nil {
		return nil, fmt.Errorf("loadFromConfig: %w", err)
	}
	return confs, nil
}

func EnableMiddleware() bool {
	return config.DeepGet("ratelimiter.middleware.enable").Bool(false)
}

func getCPUThreshold() int64 {
	return int64(config.DeepGet("ratelimiter.middleware.cpu_threshold").Int(90))
}
