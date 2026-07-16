package redis

import (
	"context"
	"crypto/tls"
	"strings"
	"time"

	"github.com/labstack/gommon/log"
	"github.com/redis/go-redis/v9"
	"github.com/redisuse/internal/config"
)

func NewRedisClient(redis config.Redis) (redis.UniversalClient, error) {
	ctx, cancelFn := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelFn()

	c, err := createClusterClient(ctx, redis)

	if err == nil {
		log.Infof("Redis connected")
		return c, nil
	}

	return nil, err
}

func createClusterClient(ctx context.Context, r config.Redis) (redis.UniversalClient, error) {
	addrs := strings.Split(r.EndPoint, ",")
	opts := &redis.ClusterOptions{Addrs: addrs}

	opts.PoolSize = r.PoolSize
	opts.MaxIdleConns = r.MaxIdleConns
	opts.MinIdleConns = r.MinIdleConns
	opts.PoolTimeout = r.PoolTimeout

	opts.TLSConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	c := redis.NewClusterClient(opts)

	if err := c.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	return c, nil
}
