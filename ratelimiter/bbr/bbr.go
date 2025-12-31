package bbr

import (
	"time"

	"github.com/go-kratos/aegis/ratelimit"
	bbrlimiter "github.com/go-kratos/aegis/ratelimit/bbr"
)

type BBR struct {
	*bbrlimiter.BBR
}

func NewLimiter(duration time.Duration, threshold int, cpuThreshold int64) *BBR {
	return &BBR{
		BBR: bbrlimiter.NewLimiter(
			bbrlimiter.WithWindow(duration),
			bbrlimiter.WithBucket(threshold),
			bbrlimiter.WithCPUThreshold(cpuThreshold*10),
		),
	}
}

func (r *BBR) AllowWithDone() (func(), bool) {
	done, err := r.BBR.Allow()
	if err != nil {
		return nil, false
	}
	return func() { done(ratelimit.DoneInfo{Err: nil}) }, true
}
