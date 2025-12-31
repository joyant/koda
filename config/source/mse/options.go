package mse

import (
	"context"

	"github.com/joyant/koda/config/source"
	"github.com/nacos-group/nacos-sdk-go/clients/config_client"
)

type mseClientKey struct{}

type MSEOptions struct {
	ServerAddr  string `env:"MSE_SERVER_ADDR,required"`
	NamespaceID string `env:"MSE_NAMESPACE,required"`
	AccessKey   string `env:"MSE_ACCESSKEY,required"`
	SecretKey   string `env:"MSE_SECRETKEY,required"`
	Group       string `env:"MSE_GROUP,required"`
	DataID      string `env:"MSE_DATAID,required"`
	LogDir      string `env:"MSE_LOG_DIR,empty"`
	CacheDir    string `env:"MSE_CACHE_DIR,empty"`
}

type MSEClient struct {
	Client config_client.IConfigClient
	Opts   *MSEOptions
}

// WithPath sets the path to file
func WithClient(c *MSEClient) source.Option {
	return func(o *source.Options) {
		if o.Context == nil {
			o.Context = context.Background()
		}
		o.Context = context.WithValue(o.Context, mseClientKey{}, c)
	}
}
