package redis

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const (
	addr     = "localhost:6379"
	pass     = ""
	db       = 0
	pool     = 10
	showLogs = true
	isDocker = true
)

func TestNew(t *testing.T) {
	rdcon := New(addr, pass, db, pool, showLogs, isDocker)
	assert.NotNil(t, rdcon, "The rdcon (redis connect) instance must not be null")
	assert.Equal(t, addr, rdcon.Addr, "The address of the rdcon (redis connect) instance must be the same as the one provided")
	assert.Equal(t, pass, rdcon.Password, "The password of the rdcon (redis connect) instance must be the same as the one provided")
	assert.Equal(t, db, rdcon.DB, "The database number of the rdcon (redis connect) instance must be the same as the one provided")
	assert.Equal(t, pool, rdcon.PoolSize, "The pool size of the rdcon (redis connect) instance must be the same as the one provided")
}

func TestSetAndGet(t *testing.T) {
	ctx := context.Background()
	rd := New(addr, pass, db, pool, showLogs, isDocker)
	go rd.ConnectWithRetry(ctx)
	time.Sleep(time.Second * 2)

	key := "sabesp-key-123456"
	value := `{"code":"39399x", "name":"Carlos Sabesp"}`
	ttl := time.Minute

	err := rd.Set(key, value, ttl)
	assert.Nil(t, err, "Error when trying to Set with TTL")

	retrievedValue, err := rd.Get(key)
	assert.Nil(t, err, "Error trying to retrieve value in Get")
	assert.Equal(t, value, retrievedValue, "The value returned by Get is not equal to the defined value")
}

func TestRedisConnection(t *testing.T) {
	ctx := context.Background()
	redisDB := New("localhost:6379", "", 0, 0, showLogs, isDocker)

	go redisDB.ConnectWithRetry(ctx)
	time.Sleep(5 * time.Second) // Wait for the connection to stabilize

	client := redisDB.GetClient()
	assert.NotNil(t, client, "Redis client should not be null")

	// Testing a simple SET and GET
	err := client.Set(ctx, "testKey", "testValue", 0).Err()
	assert.NoError(t, err, "Error setting key in Redis")

	val, err := client.Get(ctx, "testKey").Result()
	assert.NoError(t, err, "Error getting key from Redis")
	assert.Equal(t, "testValue", val, "Value of key testKey should be testValue")

	err = redisDB.Close()
	assert.NoError(t, err, "Error closing Redis connection")
}
