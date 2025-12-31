package mse

import (
	"time"

	"github.com/joyant/koda/config/source"
	"github.com/nacos-group/nacos-sdk-go/vo"
)

const DEFAULT_GROUP string = "DEFAULT_GROUP"

type mse struct {
	client *MSEClient
	opts   source.Options
}

func (s *mse) Read() (*source.ChangeSet, error) {
	configContent, err := s.client.Client.GetConfig(vo.ConfigParam{
		Group:  s.client.Opts.Group,
		DataId: s.client.Opts.DataID,
	})
	if err != nil {
		return nil, err
	}

	cs := &source.ChangeSet{
		Format:    s.opts.Format,
		Source:    s.String(),
		Timestamp: time.Now(),
		Data:      []byte(configContent),
	}
	cs.Checksum = cs.Sum()

	return cs, nil
}

func (s *mse) String() string {
	return "mse"
}

func (s *mse) Watch() (source.Watcher, error) {
	return newWatcher(s)
}

func (s *mse) Write(cs *source.ChangeSet) error {
	return nil
}

func NewSource(opts ...source.Option) source.Source {
	options := source.NewOptions(opts...)
	mseClient, ok := options.Context.Value(mseClientKey{}).(*MSEClient)
	if !ok {
		panic("mse client value error")
	}

	return &mse{opts: options, client: mseClient}
}
