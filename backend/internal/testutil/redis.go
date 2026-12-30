package testutil

import (
	"testing"

	"basekarya-backend/internal/infrastructure"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

// NewTestRedis starts an in-memory Redis server and returns the app's client for it.
func NewTestRedis(t *testing.T) *infrastructure.RedisClientProvider {
	t.Helper()

	client := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = client.Close() })

	return &infrastructure.RedisClientProvider{Client: client}
}
