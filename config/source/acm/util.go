package acm

import (
	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
)

func GetAcmClient(opts *ACMOptions) (*ACMClient, error) {
	acmOpts := constant.ClientConfig{
		Endpoint:            opts.Endpoint,
		NamespaceId:         opts.NamespaceID,
		AccessKey:           opts.AccessKey,
		SecretKey:           opts.SecretKey,
		TimeoutMs:           5 * 1000, // 5 seconds
		NotLoadCacheAtStart: true,
		//LogDir:              opts.LogDir,
		//CacheDir:            opts.CacheDir,
	}
	configClient, err := clients.CreateConfigClient(map[string]any{
		"clientConfig": acmOpts,
	})
	if err != nil {
		return nil, err
	}

	return &ACMClient{
		Client: configClient,
		Opts:   opts,
	}, nil
}
