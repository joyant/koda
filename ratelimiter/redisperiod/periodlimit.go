package redisperiod

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

var periodScript = redis.NewScript(`local limit = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local num = tonumber(ARGV[3])
local current = redis.call("INCRBY", KEYS[1], num)
if current == num then
    redis.call("expire", KEYS[1], window)
end
if current <= limit then
    return {current, 1}
else
    return {current, 0}
end`)

type PeriodLimit struct {
	threshold int
	duration  time.Duration
	client    redis.Scripter
}

func NewDayLimiter(days int, threshold int, client redis.Scripter, location *time.Location) *PeriodLimit {
	now := time.Now().In(location)
	t := subAfterOfDay(now, days)
	return NewLimiter(t, threshold, client)
}

func NewLimiter(duration time.Duration, threshold int, client redis.Scripter) *PeriodLimit {
	limiter := &PeriodLimit{
		duration:  duration,
		threshold: threshold,
		client:    client,
	}
	return limiter
}

func (h *PeriodLimit) Take(ctx context.Context, key string) (int, error) {
	return h.TakeN(ctx, key, 1)
}

func (h *PeriodLimit) TakeN(ctx context.Context, key string, n int) (int, error) {
	resp, err := periodScript.Run(ctx, h.client, []string{key},
		strconv.Itoa(h.threshold),
		strconv.Itoa(int(h.duration.Seconds())),
		strconv.Itoa(n),
	).Result()
	if err != nil {
		return -1, fmt.Errorf("take permit: %w", err)
	}

	codes, ok := resp.([]any)
	if ok && len(codes) == 2 {
		current, ok1 := codes[0].(int64)
		allow, ok2 := codes[1].(int64)
		if ok1 && ok2 {
			if allow == 1 {
				return int(current), nil
			} else {
				return int(current), fmt.Errorf("over threshold")
			}
		}
	}

	return -1, fmt.Errorf("can not parse codes : %v", codes)
}

func beginOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, t.Location())
}

func afterOfDay(t time.Time, days int) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day+days, 0, 0, 0, 0, t.Location())
}

func subAfterOfDay(t time.Time, days int) time.Duration {
	if days <= 0 {
		return 0
	}
	return afterOfDay(t, days).Sub(t)
}
