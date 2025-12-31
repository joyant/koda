package acm

import (
	"context"

	"github.com/joyant/koda/config/source"
	"github.com/nacos-group/nacos-sdk-go/clients/config_client"
)

type acmClientKey struct{}

type ACMOptions struct {
	Endpoint    string `env:"ACM_ENDPOINT,required"`
	NamespaceID string `env:"ACM_NAMESPACE,required"`
	AccessKey   string `env:"ACM_ACCESSKEY,required"`
	SecretKey   string `env:"ACM_SECRETKEY,required"`
	Group       string `env:"ACM_GROUP,required"`
	DataID      string `env:"ACM_DATAID,required"`
	LogDir      string `env:"ACM_LOG_DIR,empty"`
	CacheDir    string `env:"ACM_CACHE_DIR,empty"`
}

type ACMClient struct {
	Client config_client.IConfigClient
	Opts   *ACMOptions
}

// WithPath sets the path to file
func WithClient(c *ACMClient) source.Option {
	return func(o *source.Options) {
		if o.Context == nil {
			o.Context = context.Background()
		}
		o.Context = context.WithValue(o.Context, acmClientKey{}, c)
	}
}
