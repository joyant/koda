package tokenbucket

import (
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"
)

type TokenBucket struct {
	duration  time.Duration
	threshold int
	*rate.Limiter
	keys atomic.Value
}

func NewLimiter(duration time.Duration, threshold int) *TokenBucket {
	return &TokenBucket{
		duration:  duration,
		threshold: threshold,
		Limiter:   rate.NewLimiter(rate.Every(duration), threshold),
	}
}

func (r *TokenBucket) AllowKey(key string) bool {
	if _, ok := r.GetKeys()[key]; !ok {
		return true
	}
	return r.Allow()
}

func (r *TokenBucket) GetKeys() map[string]struct{} {
	if m, ok := r.keys.Load().(map[string]struct{}); ok {
		return m
	}
	return nil
}

func (r *TokenBucket) SetKeys(keys map[string]struct{}) {
	r.keys.Store(keys)
}

func (r *TokenBucket) SetParams(duration time.Duration, threshold int) bool {
	if r.duration == duration && r.threshold == threshold {
		return false
	}
	r.Limiter.SetLimit(rate.Every(duration))
	r.Limiter.SetBurst(threshold)
	return true
}

func (r *TokenBucket) SetSliceKeys(keys []string) {
	m := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		m[key] = struct{}{}
	}
	r.SetKeys(m)
}
