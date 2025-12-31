package acm

import (
	"time"

	"github.com/nacos-group/nacos-sdk-go/vo"

	"github.com/joyant/koda/config/source"
)

type watcher struct {
	acmClient   *acm
	contentChan chan string
	exit        chan bool
}

func newWatcher(acmInstance *acm) (source.Watcher, error) {
	// listening config update
	contentChan := make(chan string)
	err := acmInstance.client.Client.ListenConfig(vo.ConfigParam{
		DataId: acmInstance.client.Opts.DataID,
		Group:  acmInstance.client.Opts.Group,
		OnChange: func(namespace, group, dataId, data string) {
			contentChan <- data
		},
	})
	if err != nil {
		return nil, err
	}

	return &watcher{
		acmClient:   acmInstance,
		contentChan: contentChan,
		exit:        make(chan bool),
	}, nil
}

func (w *watcher) Next() (*source.ChangeSet, error) {
	// is it closed?
	select {
	case <-w.exit:
		return nil, source.ErrWatcherStopped
	default:
	}

	// try get the event
	select {
	case data := <-w.contentChan:
		cs := &source.ChangeSet{
			Format:    w.acmClient.opts.Format,
			Source:    w.acmClient.String(),
			Timestamp: time.Now(),
			Data:      []byte(data),
		}
		cs.Checksum = cs.Sum()
		return cs, nil
	case <-w.exit:
		return nil, source.ErrWatcherStopped
	}
}

func (w *watcher) Stop() error {
	w.acmClient.client.Client.CancelListenConfig(vo.ConfigParam{
		DataId: w.acmClient.client.Opts.DataID,
		Group:  w.acmClient.client.Opts.Group,
	})
	return nil
}
