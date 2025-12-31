package log

import (
	"fmt"
	"time"

	"github.com/joyant/koda/config"
)

// Config holds the configuration for logging
type Config struct {
	// Dir is the directory for log files
	Dir string `yaml:"dir" json:"dir" toml:"dir"`
	// Name is the name of the log file
	Name string `yaml:"name" json:"name" toml:"name"`
	// Level is the logging level
	Level string `yaml:"level" json:"level" toml:"level"`
	// TimeEncoder specifies the time format for logs
	TimeEncoder string `yaml:"time_encoder" json:"time_encoder" toml:"time_encoder"`
	// AddCaller indicates whether to add caller information
	AddCaller bool `yaml:"add_caller" json:"add_caller" toml:"add_caller"`
	// MaxSize is the maximum size of a log file in MB
	MaxSize int `yaml:"max_size" json:"max_size" toml:"max_size"`
	// MaxAge is the maximum retention time for log files in days
	MaxAge int `yaml:"max_age" json:"max_age" toml:"max_age"`
	// MaxBackup is the maximum number of log file backups
	MaxBackup int `yaml:"max_backup" json:"max_backup" toml:"max_backup"`
	// Interval is the interval for flushing logs to disk
	Interval   time.Duration `yaml:"interval" json:"interval" toml:"interval"`
	CallerSkip int           `yaml:"caller_skip" json:"caller_skip" toml:"caller_skip"`
	// Async log output (not supported yet)
	Async   bool `yaml:"async" json:"async" toml:"async"`
	Debug   bool `yaml:"debug" json:"debug" toml:"debug"`
	Discard bool `yaml:"discard" json:"discard" toml:"discard"`

	// DisableSentry
	SentryLevel        string   `yaml:"sentry_level" json:"sentry_level" toml:"sentry_level"`
	DisableSentry      bool     `yaml:"disable_sentry" json:"disable_sentry" toml:"disable_sentry"`
	SentryIgnoreErrors []string `yaml:"sentry_ignore_errors" json:"sentry_ignore_errors" toml:"sentry_ignore_errors"`

	// Configuration key
	configKey string
}

// Filename returns the full path of the log file
func (config *Config) Filename() string {
	return fmt.Sprintf("%s/%s", config.Dir, config.Name)
}

// FromConfig loads configuration from the given key
func FromConfig(key string) *Config {
	var conf *Config = DefaultConfig()
	if err := config.DeepGet(key).Scan(conf); err != nil {
		panic(err)
	}
	conf.configKey = key
	return conf
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		Name:       "app.log",
		Dir:        ".",
		Level:      "info",
		MaxSize:    1000, // 500M
		MaxAge:     1,    // 1 day
		MaxBackup:  10,   // 10 backup
		Interval:   24 * time.Hour,
		CallerSkip: 1,
		AddCaller:  false,
		Async:      true,
	}
}

func (config *Config) Build() *Logger {
	logger := newLogger(config)
	return logger
}
