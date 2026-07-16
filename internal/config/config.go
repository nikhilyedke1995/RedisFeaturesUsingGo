package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Redis struct {
	EndPoint     string        `envconfig:"ENDPOINT" default:"localhost:6379" desc:"Redis server address"`
	PoolSize     int           `envconfig:"POOL_SIZE" default:"0" desc:"Maximum number of connection in Redis connection pool"`
	MinIdleConns int           `envconfig:"MIN_IDLE_CONNS" default:"0" desc:"The minimum number of idle connections in redis connection pool"`
	MaxIdleConns int           `envconfig:"MAX_IDLE_CONNS" default:"0" desc:"The maximum number of idle connections in redis connection pool"`
	PoolTimeout  time.Duration `envconfig:"POOL_TIMEOUT" default:"0s" desc:"The maximum time to wait for a connection from the redis connection pool"`
	Username     string        `envconfig:"USERNAME" default:"" desc:"username"`
	ClusterName  string        `envconfig:"CLUSTER_NAME" default:"" desc:"the name of redis cluster "`
}

func InitRedisConfig() Redis {
	var redis Redis

	for prefix, spec := range map[string]any{
		"ENDPOINT":       &redis.EndPoint,
		"POOL_SIZE":      &redis.PoolSize,
		"MIN_IDLE_CONNS": &redis.MinIdleConns,
		"MAX_IDLE_CONNS": &redis.MaxIdleConns,
		"POOL_TIMEOUT":   &redis.PoolTimeout,
		"USERNAME":       &redis.Username,
		"CLUSTER_NAME":   &redis.ClusterName,
	} {
		if err := envconfig.Process(prefix, spec); err != nil {
			panic(fmt.Errorf("failed to process %s: %v", prefix, err))
		}
	}

	return redis
}

var RedisConfig = InitRedisConfig()
