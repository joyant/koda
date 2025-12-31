package sentry

import (
	"regexp"

	"github.com/getsentry/sentry-go"
	"github.com/joyant/koda/config"
	"github.com/samber/lo"
)

// Config holds the configuration for Sentry
type Config struct {
	// The DSN to use. If the DSN is not set, the client is effectively
	// disabled.
	Dsn string `yaml:"dsn" json:"dsn" toml:"dsn"`

	// In debug mode, the debug information is printed to stdout to help you
	// understand what sentry is doing.
	Debug bool `yaml:"debug" json:"debug" toml:"debug"`

	// Configures whether SDK should generate and attach stacktraces to pure
	// capture message calls.
	AttachStacktrace bool `yaml:"attachStacktrace" json:"attachStacktrace" toml:"attachStacktrace"`

	// The sample rate for event submission in the range [0.0, 1.0]. By default,
	// all events are sent. Thus, as a historical special case, the sample rate
	// 0.0 is treated as if it was 1.0. To drop all events, set the DSN to the
	// empty string.
	SampleRate float64 `yaml:"sampleRate" json:"sampleRate" toml:"sampleRate"`

	// The sample rate for sampling traces in the range [0.0, 1.0].
	TracesSampleRate float64 `yaml:"tracesSampleRate" json:"tracesSampleRate" toml:"tracesSampleRate"`

	// List of regexp strings that will be used to match against event's message
	// and if applicable, caught errors type and value.
	// If the match is found, then a whole event will be dropped.
	IgnoreErrors []string `yaml:"ignoreErrors" json:"ignoreErrors" toml:"ignoreErrors"`

	// The server name to be reported.
	ServerName string `yaml:"serverName" json:"serverName" toml:"serverName"`

	// The release to be sent with events.
	Release string `yaml:"release" json:"release" toml:"release"`

	// The dist to be sent with events.
	Dist string `yaml:"dist" json:"dist" toml:"dist"`

	// The environment to be sent with events.
	Environment string `yaml:"environment" json:"environment" toml:"environment"`

	// Maximum number of breadcrumbs.
	MaxBreadcrumbs int `yaml:"maxBreadcrumbs" json:"maxBreadcrumbs" toml:"maxBreadcrumbs"`

	// List of regexp strings that will be used to match against event's error detail
	IgnoreEventsError *IgnoreEventsError `yaml:"ignoreEventsError" json:"ignoreEventsError" toml:"ignoreEventsError"`
}

type IgnoreEventsError struct {
	Switch bool     `yaml:"switch" json:"switch" toml:"switch"`
	Regexp []string `yaml:"regexp" json:"regexp" toml:"regexp"`
}

// FromConfig loads configuration from the given key
func FromConfig(key string) *Config {
	var conf *Config = DefaultConfig()
	if err := config.DeepGet(key).Scan(conf); err != nil {
		panic(err)
	}
	return conf
}

// DefaultConfig returns the default configuration
// Note: It's not fully usable by default because DSN cannot be determined automatically
func DefaultConfig() *Config {
	return &Config{
		Dsn:        "",
		Debug:      false,
		Release:    "latest",
		ServerName: "myapp",
	}
}

// Build initializes the Sentry client
func (config *Config) Build() {
	sentry.Init(config.convertToSentryClientOptions())
}

func (config *Config) convertToSentryClientOptions() sentry.ClientOptions {
	return sentry.ClientOptions{
		Dsn:              config.Dsn,
		Debug:            config.Debug,
		AttachStacktrace: config.AttachStacktrace,
		SampleRate:       config.SampleRate,
		TracesSampleRate: config.TracesSampleRate,
		IgnoreErrors:     config.IgnoreErrors, // message ignore
		ServerName:       config.ServerName,
		Release:          config.Release,
		Dist:             config.Dist,
		Environment:      config.Environment,
		MaxBreadcrumbs:   config.MaxBreadcrumbs,
		BeforeSend: lo.Ternary(
			config.IgnoreEventsErrorsSwitch(),
			config.IgnoreEventsErrorsLoadRegexp().BeforeSend(),
			nil,
		),
	}
}

type IgnoreEventsErrors struct {
	ignoreErrors []*regexp.Regexp
}

// IgnoreEventsErrorsSwitch to control whether to use the beforeSend functionality
func (cfg *Config) IgnoreEventsErrorsSwitch() bool {
	if cfg.IgnoreEventsError != nil && (cfg.IgnoreEventsError.Switch && len(cfg.IgnoreEventsError.Regexp) > 0) {
		return true
	}
	return false
}

// IgnoreEventsErrorsLoadRegexp compiles regular expressions for filtering errors
func (cfg *Config) IgnoreEventsErrorsLoadRegexp() *IgnoreEventsErrors {
	if cfg.IgnoreEventsError == nil {
		return &IgnoreEventsErrors{}
	}
	regexps := make([]*regexp.Regexp, 0)
	for _, match := range cfg.IgnoreEventsError.Regexp {
		r, err := regexp.Compile(match)
		if err == nil {
			regexps = append(regexps, r)
		}
	}
	return &IgnoreEventsErrors{
		ignoreErrors: regexps,
	}
}

func (iee *IgnoreEventsErrors) BeforeSend() func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
	return func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
		if event.Extra != nil {
			if err, ok := event.Extra["error"].(string); ok {
				for _, pattern := range iee.ignoreErrors {
					if pattern.Match([]byte(err)) {
						return nil
					}
				}
			} else if err, ok := event.Extra["err"].(string); ok {
				for _, pattern := range iee.ignoreErrors {
					if pattern.Match([]byte(err)) {
						return nil
					}
				}
			}
		}
		return event
	}
}
