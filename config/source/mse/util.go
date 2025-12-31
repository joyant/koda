package mse

import (
	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/vo"
)

func GetMseClient(opts *MSEOptions) (*MSEClient, error) {
	serverCfg := []constant.ServerConfig{
		{
			IpAddr: opts.ServerAddr,
			Port:   8848,
		},
	}
	clientCfg := constant.ClientConfig{
		NamespaceId:         opts.NamespaceID,
		AccessKey:           opts.AccessKey,
		SecretKey:           opts.SecretKey,
		TimeoutMs:           5 * 1000, // 5 seconds
		NotLoadCacheAtStart: true,
		//LogDir:              opts.LogDir,
		//CacheDir:            opts.CacheDir,
	}
	configClient, err := clients.NewConfigClient(vo.NacosClientParam{
		ClientConfig:  &clientCfg,
		ServerConfigs: serverCfg,
	})
	if err != nil {
		return nil, err
	}

	return &MSEClient{
		Client: configClient,
		Opts:   opts,
	}, nil
}
