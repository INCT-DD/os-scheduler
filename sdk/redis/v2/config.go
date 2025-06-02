package redis

import "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/env"

var (
	REDIS_ADDR     = env.GetString("REDIS_ADDR", "127.0.0.1:6379")
	REDIS_PASSWORD = env.GetString("REDIS_PASSWORD", "")
	REDIS_DB       = env.GetInt("REDIS_DB", 0)
	REDIS_POOL     = env.GetInt("REDIS_POOL", 5)
	REDIS_USE_TLS  = env.GetBool("REDIS_USE_TLS", false)
	REDIS_TIMEOUT  = env.GetInt64("REDIS_TIMEOUT", 6)
)
