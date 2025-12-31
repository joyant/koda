package bbr

import (
	"math/rand"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-kratos/aegis/ratelimit"
)

func TestBBR_AllowWithDone(t *testing.T) {
	limiter := NewLimiter(5*time.Second, 50, 80)
	var wg sync.WaitGroup
	var drop int64
	var total int64
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 300; i++ {
				atomic.AddInt64(&total, 1)
				done, err := limiter.Allow()
				if err != nil {
					atomic.AddInt64(&drop, 1)
				} else {
					count := rand.Intn(100)
					time.Sleep(time.Millisecond * time.Duration(count))
					done(ratelimit.DoneInfo{})
				}
			}
		}()
	}
	go func() {
		for {
			t.Logf("\nstat: %+v", limiter.Stat())
			time.Sleep(time.Millisecond * 500)
		}
	}()
	wg.Wait()
	t.Log("\ntotal: ", total, "drop: ", drop)
}
