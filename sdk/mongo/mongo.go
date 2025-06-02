package mongo

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"sync"
	"time"

	connects "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/connects"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDB struct with retry and mutex
type MongoDB struct {
	client *mongo.Client
	Db     *mongo.Database
	config Config
	mu     sync.RWMutex
}

// Configuration structure
type Config struct {
	Srv     string
	DbName  string
	Host    string
	User    string
	Pass    string
	Options string

	SetConnectTimeout         time.Duration
	SetServerSelectionTimeout time.Duration
	MaxBackoff                time.Duration

	TlsSecure bool

	ShowLogs bool
	IsDocker bool
}

// Default configuration
var configDefault = Config{
	Srv:                       "mongodb",
	DbName:                    "admin",
	Host:                      "localhost:27017",
	User:                      "root",
	Pass:                      "password",
	Options:                   "retryWrites=true&w=majority",
	SetConnectTimeout:         10 * time.Second,
	SetServerSelectionTimeout: 3 * time.Second, // Now it detects fails faster
	MaxBackoff:                30 * time.Second,
	TlsSecure:                 false,
	ShowLogs:                  true,
	IsDocker:                  false,
}

// New initializes MongoDB with configuration
func New(cfg ...Config) *MongoDB {
	finalCfg := configDefault // Default values

	if len(cfg) > 0 {
		overrideConfig(&finalCfg, cfg[0])
	}

	return &MongoDB{config: finalCfg}
}

// Override default configuration with custom values
func overrideConfig(defaultCfg *Config, customCfg Config) {
	if customCfg.Srv != "" {
		defaultCfg.Srv = customCfg.Srv
	}
	if customCfg.DbName != "" {
		defaultCfg.DbName = customCfg.DbName
	}
	if customCfg.Host != "" {
		defaultCfg.Host = customCfg.Host
	}
	if customCfg.User != "" {
		defaultCfg.User = customCfg.User
	}
	if customCfg.Pass != "" {
		defaultCfg.Pass = customCfg.Pass
	}
	if customCfg.Options != "" {
		defaultCfg.Options = customCfg.Options
	}
	if customCfg.SetConnectTimeout != 0 {
		defaultCfg.SetConnectTimeout = customCfg.SetConnectTimeout
	}
	if customCfg.SetServerSelectionTimeout != 0 {
		defaultCfg.SetServerSelectionTimeout = customCfg.SetServerSelectionTimeout
	}
	if customCfg.MaxBackoff != 0 {
		defaultCfg.MaxBackoff = customCfg.MaxBackoff
	}
	defaultCfg.TlsSecure = customCfg.TlsSecure
	defaultCfg.ShowLogs = customCfg.ShowLogs
}

// ConnectWithRetry establishes a MongoDB connection with retry
func (m *MongoDB) ConnectWithRetry(ctx context.Context, mcg *connects.MongoConnGroup) {
	backoff := 2 * time.Second
	var lastErr error

	for {
		select {
		case <-ctx.Done():
			if m.config.ShowLogs {
				log.Printf("⏹️ MongoDB %v retry stopped (context canceled)", m.config.DbName)
			}
			return
		default:
			if m.isConnected() {
				if m.config.ShowLogs {
					log.Printf("✅ MongoDB %v already connected, skipping reconnection", m.config.DbName)
				}
				go m.monitorConnection(ctx, mcg) // Restart monitoring after reconnecting
				return
			}

			url := ""
			if m.config.IsDocker {

				url = fmt.Sprintf(
					"%s://%s:%s@%s/%s?%s",
					m.config.Srv, m.config.User, m.config.Pass, m.config.Host, m.config.DbName, m.config.Options,
				)

				fmt.Println("Setting MongoDB URL for Docker...")
				fmt.Println(url)

			} else {

				url = fmt.Sprintf(
					"%s://%s:%s@%s/%s?%s",
					m.config.Srv, m.config.User, m.config.Pass, m.config.Host, m.config.DbName, m.config.Options,
				)

				fmt.Println("Setting MongoDB URL for local...")
				fmt.Println(url)

			}

			clientOptions := options.Client().
				ApplyURI(url).
				SetConnectTimeout(m.config.SetConnectTimeout).
				SetServerSelectionTimeout(m.config.SetServerSelectionTimeout)

			if m.config.TlsSecure {
				clientOptions.SetTLSConfig(&tls.Config{MinVersion: tls.VersionTLS12})
			}

			client, err := mongo.Connect(ctx, clientOptions)
			if err == nil {
				err = client.Ping(ctx, nil)
				if err == nil {
					m.mu.Lock()
					if m.client != nil {
						m.client.Disconnect(ctx)
					}
					m.client = client
					m.Db = client.Database(m.config.DbName)

					mcg.SetDatabase(m.config.DbName, m.Db)

					m.mu.Unlock()

					if m.config.ShowLogs {
						log.Printf("✅ Connected to MongoDB %v successfully!", m.config.DbName)
					}

					// Restarts continuous monitoring
					go m.monitorConnection(ctx, mcg)
					return
				}
			}

			if err != nil {
				if lastErr == nil || lastErr.Error() != err.Error() {
					if m.config.ShowLogs {
						log.Printf("⚠️ MongoDB %v connection error: %v", m.config.DbName, err)
					}
					lastErr = err
				}
			}

			backoff *= 2
			if backoff > m.config.MaxBackoff {
				backoff = m.config.MaxBackoff
			}
			if m.config.ShowLogs {
				log.Printf("⏳ Trying to reconnect MongoDB %v in %v...", m.config.DbName, backoff)
			}
			time.Sleep(backoff)
		}
	}
}

// monitorConnection periodically checks if MongoDB is still alive
func (m *MongoDB) monitorConnection(ctx context.Context, mcg *connects.MongoConnGroup) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			if m.config.ShowLogs {
				log.Println("⏹️ Stopping MongoDB connection monitor")
			}
			return
		case <-ticker.C:
			if !m.isConnected() {
				if m.config.ShowLogs {
					log.Println("⚠️ MongoDB connection lost, attempting to reconnect...")
				}
				go m.ConnectWithRetry(ctx, mcg) // Now always restarts correctly
				return
			}
		}
	}
}

// isConnected checks if MongoDB is already connected
func (m *MongoDB) isConnected() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.client == nil {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := m.client.Ping(ctx, nil)
	return err == nil
}

// Close the MongoDB connection securely
func (m *MongoDB) Close(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.client != nil {
		err := m.client.Disconnect(ctx)
		m.client = nil
		m.Db = nil
		return err
	}
	return nil
}
