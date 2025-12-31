package ratelimiter

import (
	"time"

	"github.com/joyant/koda/ratelimiter/bbr"
)

var middlewareLimiter = bbr.NewLimiter(time.Second*10, 100, getCPUThreshold())

func GetMiddlewareLimiter() *bbr.BBR {
	return middlewareLimiter
}
