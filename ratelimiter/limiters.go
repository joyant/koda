package ratelimiter

import (
	"fmt"
	"sync"
	"time"

	"github.com/joyant/koda/log"
	"github.com/joyant/koda/ratelimiter/tokenbucket"
)

var limiters = sync.Map{}

type Limiter interface {
	Allow() bool
}

func Get(id string) Limiter {
	limit, ok := limiters.Load(id)
	if !ok {
		return nil
	}
	return limit.(Limiter)
}

func BuildFromConfig() error {
	confs, err := LoadFromConfig()
	if err != nil {
		return fmt.Errorf("BuildFromConfig: %w", err)
	}

	confMap := make(map[string]Config, len(confs))
	for _, conf := range confs {
		if conf.Enable {
			confMap[conf.ID] = conf
		}
	}

	deleteIDs := make([]string, 0)
	updateIDs := make([]string, 0)
	createIDs := make([]string, 0)
	limiters.Range(func(key, value any) bool {
		id := key.(string)
		if _, ok := confMap[id]; !ok {
			limiters.Delete(id)
			deleteIDs = append(deleteIDs, id)
		}
		return true
	})

	for id, conf := range confMap {
		if limit := Get(id); limit == nil {
			limit := tokenbucket.NewLimiter(time.Duration(conf.Duration), conf.Threshold)
			limiters.Store(id, limit)
			createIDs = append(createIDs, id)
		} else {
			timeRate := limit.(*tokenbucket.TokenBucket)
			updated := timeRate.SetParams(time.Duration(conf.Duration), conf.Threshold)
			if updated {
				updateIDs = append(updateIDs, id)
			}
		}
	}

	log.Info("ratelimiter.BuildFromConfig", log.Any("delete", deleteIDs), log.Any("update", updateIDs), log.Any("create", createIDs))
	return nil
}
