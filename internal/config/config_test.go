package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfigTest(t *testing.T) {
	t.Setenv("ENDPOINT", "abc")
	t.Setenv("POOL_SIZE", "100")
	t.Setenv("MIN_IDLE_CONNS", "10")
	t.Setenv("MAX_IDLE_CONNS", "10")
	t.Setenv("POOL_TIMEOUT", "10")
	t.Setenv("USERNAME", "user")
	t.Setenv("CLUSTER_NAME", "abc")

	redis := InitRedisConfig()

	assert.Equal(t, "abc", redis.EndPoint)
	assert.Equal(t, "100", redis.PoolSize)
	assert.Equal(t, "10", redis.MaxIdleConns)
	assert.Equal(t, "10", redis.MinIdleConns)
	assert.Equal(t, "10", redis.PoolTimeout)
	assert.Equal(t, "user", redis.Username)
	assert.Equal(t, "abc", redis.ClusterName)

}
