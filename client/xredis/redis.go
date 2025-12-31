package xredis

import (
	"context"

	"github.com/go-redis/redis/v8"
	"github.com/joyant/koda/log"
)

// Build creates a new redis.Client instance
func (c *Config) Build() *redis.Client {
	options := &redis.Options{
		Addr:         c.Addr,
		Password:     c.Password,
		DB:           c.DB,
		PoolSize:     c.PoolSize,
		MinIdleConns: c.MinIdleConns,
		IdleTimeout:  c.IdleTimeout,
		DialTimeout:  c.DialTimeout,
		ReadTimeout:  c.ReadTimeout,
		WriteTimeout: c.WriteTimeout,
	}

	client := redis.NewClient(options)

	// Ping to check connection
	ctx, cancel := context.WithTimeout(context.Background(), c.DialTimeout)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Panic("failed to connect redis", log.FieldMod("redis"), log.FieldErr(err))
	}

	return client
}
