package jaeger

import (
	"time"

	"github.com/joyant/koda/config"
	"github.com/joyant/koda/log"
	"github.com/joyant/koda/util/xdefer"
	"github.com/opentracing/opentracing-go"
	"github.com/uber/jaeger-client-go"
	jconfig "github.com/uber/jaeger-client-go/config"
)

// Config ...
type Config struct {
	ServiceName      string                  `yaml:"service-name" json:"service-name" toml:"service-name"`
	Sampler          *jconfig.SamplerConfig  `yaml:"sampler" json:"sampler" toml:"sampler"`
	Reporter         *jconfig.ReporterConfig `yaml:"reporter" json:"reporter" toml:"reporter"`
	Headers          *jaeger.HeadersConfig   `yaml:"headers" json:"headers" toml:"headers"`
	EnableRPCMetrics bool                    `yaml:"enable_rpc_metrics" json:"enable_rpc_metrics" toml:"enable_rpc_metrics"`
	tags             []opentracing.Tag
	options          []jconfig.Option
	PanicOnError     bool `yaml:"panic_on_error" json:"panic_on_error" toml:"panic_on_error"`
}

// RawConfig ...
func FromConfig(key string) *Config {
	var conf *Config = DefaultConfig()
	if err := config.DeepGet(key).Scan(conf); err != nil {
		panic(err)
	}
	return conf
}

// DefaultConfig ...
func DefaultConfig() *Config {
	agentAddr := "127.0.0.1:6831"
	headerName := "x-tracing-id"
	return &Config{
		ServiceName: "unknown",
		Sampler: &jconfig.SamplerConfig{
			Type:  "const",
			Param: 1,
		},
		Reporter: &jconfig.ReporterConfig{
			LogSpans:            false,
			BufferFlushInterval: 1 * time.Second,
			LocalAgentHostPort:  agentAddr,
		},
		EnableRPCMetrics: true,
		Headers: &jaeger.HeadersConfig{
			TraceBaggageHeaderPrefix: "ctx-",
			TraceContextHeaderName:   headerName,
		},
		tags: []opentracing.Tag{
			{Key: "hostname", Value: "127.0.0.1"},
		},
		PanicOnError: true,
	}
}

// WithTag ...
func (config *Config) WithTag(tags ...opentracing.Tag) *Config {
	if config.tags == nil {
		config.tags = make([]opentracing.Tag, 0)
	}
	config.tags = append(config.tags, tags...)
	return config
}

// WithOption ...
func (config *Config) WithOption(options ...jconfig.Option) *Config {
	if config.options == nil {
		config.options = make([]jconfig.Option, 0)
	}
	config.options = append(config.options, options...)
	return config
}

// Build ...
func (config *Config) Build(options ...jconfig.Option) opentracing.Tracer {
	var configuration = jconfig.Configuration{
		ServiceName: config.ServiceName,
		Sampler:     config.Sampler,
		Reporter:    config.Reporter,
		RPCMetrics:  config.EnableRPCMetrics,
		Headers:     config.Headers,
		Tags:        config.tags,
	}
	//log.Info("trace", log.Any("configuration", configuration))

	tracer, closer, err := configuration.NewTracer(config.options...)
	if err != nil {
		if config.PanicOnError {
			log.Panic("new jaeger", log.FieldMod("jaeger"), log.FieldErr(err))
		} else {
			log.Error("new jaeger", log.FieldMod("jaeger"), log.FieldErr(err))
		}
	}
	xdefer.Register(closer.Close)
	return tracer
}
