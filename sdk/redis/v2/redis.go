package redis

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
)

var (
	redisTimeout = time.Duration(REDIS_TIMEOUT) * time.Second
)

type RedisConn struct {
	Client *redis.Client
	mu     sync.RWMutex
	opts   redis.Options

	Addr     string
	Password string
	DB       int
	PoolSize int

	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration

	ShowLogs bool
	IsDocker bool
}

func redisURLFromOptions(opts *redis.Options) string {
	scheme := "redis"

	// TLS? Use rediss://
	if opts.TLSConfig != nil {
		scheme = "rediss"
	}

	// Extract host and port from Addr
	host := "localhost"
	port := "6379"
	if strings.Contains(opts.Addr, ":") {
		parts := strings.Split(opts.Addr, ":")
		host = parts[0]
		port = parts[1]
	}

	// Build auth string
	auth := ""
	if opts.Username != "" {
		auth = opts.Username
	}
	if opts.Password != "" {
		if auth != "" {
			auth += ":" + opts.Password
		} else {
			auth = ":" + opts.Password
		}
	}
	if auth != "" {
		auth += "@"
	}

	// Final URL
	return fmt.Sprintf("%s://%s%s:%s/%d", scheme, auth, host, port, opts.DB)
}

func New(addr, pass string, db, pool int, showLogs, isDocker bool) *RedisConn {
	return &RedisConn{
		Addr:     addr,
		Password: pass,
		DB:       db,
		PoolSize: pool,
		ShowLogs: showLogs,
		IsDocker: isDocker,
	}
}

func (rc *RedisConn) ConnectWithRetry(ctx context.Context) {
	backoff := 2 * time.Second
	maxBackoff := 60 * time.Second
	var lastErr error

	for {
		select {
		case <-ctx.Done():
			if rc.ShowLogs {
				log.Println("⏹️ Redis retry stopped (context canceled)")
			}
			return
		default:

			if rc.IsDocker {
				rc.opts = redis.Options{
					Addr:     rc.Addr,
					Password: rc.Password,
					DB:       rc.DB,
					PoolSize: rc.PoolSize,
				}

				if REDIS_USE_TLS {
					rc.opts.TLSConfig = &tls.Config{
						InsecureSkipVerify: true,
						MinVersion:         tls.VersionTLS12,
					}
				}

				fmt.Println("Setting MongoDB URL for Docker...")
				url := redisURLFromOptions(&rc.opts)
				fmt.Println(url)
			} else {

				rc.opts = redis.Options{
					Addr:     rc.Addr,
					Password: rc.Password,
					DB:       rc.DB,
					PoolSize: rc.PoolSize,
				}

				if REDIS_USE_TLS {
					rc.opts.TLSConfig = &tls.Config{
						InsecureSkipVerify: true,
						MinVersion:         tls.VersionTLS12,
					}
				}

				fmt.Println("Setting MongoDB URL for local...")
				url := redisURLFromOptions(&rc.opts)
				fmt.Println(url)
			}

			client := redis.NewClient(&rc.opts)
			_, err := client.Ping(ctx).Result()

			if err == nil {
				rc.mu.Lock()
				if rc.Client != nil {
					if rc.ShowLogs {
						log.Println("⏹️ Redis Close stopped")
					}
					rc.Client.Close()
				}

				rc.Client = client
				rc.mu.Unlock()
				if rc.ShowLogs {
					log.Println("✅ Redis connected successfully!")
				}

				// Start monitoring the connection in the background
				go rc.monitorConnection(ctx)
				return
			}

			if err != nil {
				if lastErr == nil || lastErr.Error() != err.Error() {
					if rc.ShowLogs {
						log.Printf("⚠️ Redis offline: %v. Retrying...", err)
					}
					lastErr = err
				}
			}

			client.Close()

			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
			if rc.ShowLogs {
				log.Printf("⏳ Trying to reconnect Redis in %v...", backoff)
			}
			time.Sleep(backoff)
		}
	}
}

// monitorConnection continuously checks if Redis is still alive
func (rc *RedisConn) monitorConnection(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			if rc.ShowLogs {
				log.Println("⏹️ Stopping Redis connection monitor")
			}
			return
		case <-ticker.C:
			rc.mu.RLock()
			client := rc.Client
			rc.mu.RUnlock()

			if client == nil {
				if rc.ShowLogs {
					log.Println("⚠️ Redis connection lost, attempting to reconnect...")
				}
				go rc.ConnectWithRetry(ctx)
				return
			}

			_, err := client.Ping(ctx).Result()
			if err != nil {
				if rc.ShowLogs {
					log.Println("⚠️ Redis connection lost, attempting to reconnect...")
				}
				go rc.ConnectWithRetry(ctx)
				return
			}
		}
	}
}

func (rc *RedisConn) Set(key string, value interface{}, ttl time.Duration) error {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	if rc.Client == nil {
		return errors.New("redis client was not created")
	}
	ctx, cancel := context.WithTimeout(context.Background(), redisTimeout)
	defer cancel()

	return rc.Client.Set(ctx, key, value, ttl).Err()
}

func (rc *RedisConn) Get(key string) (string, error) {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	if rc.Client == nil {
		return "", errors.New("redis client was not created")
	}

	ctx, cancel := context.WithTimeout(context.Background(), redisTimeout)
	defer cancel()

	return rc.Client.Get(ctx, key).Result()
}

func (rc *RedisConn) Del(key string) (int64, error) {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	if rc.Client == nil {
		return 0, errors.New("redis client was not created")
	}
	ctx, cancel := context.WithTimeout(context.Background(), redisTimeout)
	defer cancel()

	keys := []string{key}

	return rc.Client.Del(ctx, keys...).Result()
}

func (rc *RedisConn) TTL(key string) (time.Duration, error) {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	if rc.Client == nil {
		return 0, errors.New("redis client was not created")
	}

	ctx, cancel := context.WithTimeout(context.Background(), redisTimeout)
	defer cancel()

	return rc.Client.TTL(ctx, key).Result()
}

// Close safely closes the Redis connection
func (rc *RedisConn) Close() error {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	if rc.Client != nil {
		err := rc.Client.Close()
		rc.Client = nil
		if err != nil {
			return err
		}
		if rc.ShowLogs {
			log.Println("🛑 Redis connection closed")
		}
	}

	return nil
}

func (rc *RedisConn) GetClient() *redis.Client {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	if rc.Client != nil {
		return rc.Client
	}
	return nil
}

func (rc *RedisConn) RedisNilError() error {
	return redis.Nil
}

func (rc *RedisConn) Flush() error {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	if rc.Client == nil {
		return errors.New("redis client was not created")
	}

	ctx, cancel := context.WithTimeout(context.Background(), redisTimeout)
	defer cancel()

	return rc.Client.FlushDB(ctx).Err()
}

func (rc *RedisConn) Select(dbnumber int) error {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	if rc.Client == nil {
		return errors.New("redis client was not created")
	}

	ctx, cancel := context.WithTimeout(context.Background(), redisTimeout)
	defer cancel()

	return rc.Client.Do(ctx, "SELECT", dbnumber).Err()
}

func (rd *RedisConn) CheckConn() error {
	if rd == nil || rd.Client == nil {
		return fmt.Errorf("❌ Redis connection is nil, retrying...")
	}
	return nil
}
