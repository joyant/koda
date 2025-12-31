package acm

import (
	"time"

	"github.com/joyant/koda/config/source"
	"github.com/nacos-group/nacos-sdk-go/vo"
)

type acm struct {
	client *ACMClient
	opts   source.Options
}

func (s *acm) Read() (*source.ChangeSet, error) {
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

func (s *acm) String() string {
	return "acm"
}

func (s *acm) Watch() (source.Watcher, error) {
	return newWatcher(s)
}

func (s *acm) Write(cs *source.ChangeSet) error {
	return nil
}

func NewSource(opts ...source.Option) source.Source {
	options := source.NewOptions(opts...)
	acmClient, ok := options.Context.Value(acmClientKey{}).(*ACMClient)
	if !ok {
		panic("acm client value error")
	}

	return &acm{opts: options, client: acmClient}
}
