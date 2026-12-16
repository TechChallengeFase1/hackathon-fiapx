// Package ratelimit conta tentativas no Redis, valendo para todas as réplicas.
package ratelimit

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// Redis limita a quantidade de chamadas por chave em uma janela fixa.
type Redis struct {
	client *redis.Client
	limit  int64
	window time.Duration
}

// New permite até limit chamadas por chave a cada window.
func New(client *redis.Client, limit int64, window time.Duration) Redis {
	return Redis{client: client, limit: limit, window: window}
}

// Allow registra a chamada e informa se ainda está dentro do limite.
func (r Redis) Allow(ctx context.Context, key string) (bool, error) {
	var count *redis.IntCmd
	_, err := r.client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		count = pipe.Incr(ctx, "ratelimit:"+key)
		pipe.ExpireNX(ctx, "ratelimit:"+key, r.window)
		return nil
	})
	if err != nil {
		return false, err
	}
	return count.Val() <= r.limit, nil
}
