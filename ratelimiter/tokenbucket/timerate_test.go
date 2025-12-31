package tokenbucket

import (
	"math/rand"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/joyant/koda/util/xdebug"
)

func TestNewLimiter(t *testing.T) {
	var ts []*TokenBucket
	xdebug.MemStat()
	for i := 1; i < 10000; i++ {
		ts = append(ts, NewLimiter(time.Duration(100*i), 10*i))
	}
	xdebug.MemStat()
}

func TestTokenBucket(t *testing.T) {
	limiter := NewLimiter(time.Second, 10000)
	var wg sync.WaitGroup
	var drop int64
	var total int64
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 300; i++ {
				atomic.AddInt64(&total, 1)
				pass := limiter.Allow()
				if !pass {
					atomic.AddInt64(&drop, 1)
				} else {
					time.Sleep(time.Millisecond * time.Duration(rand.Intn(100)))
				}
			}
		}()
	}
	wg.Wait()
	t.Log("\ntotal: ", total, "drop: ", drop)
}
