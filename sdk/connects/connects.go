package connects

import (
	"fmt"
	"sync"

	rabbitMQ "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/rabbitmq/v1"
	redis "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/redis/v2"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoConnGroup struct {
	Databases map[string]*mongo.Database
	Mu        sync.RWMutex
}

type HConn struct {
	Redis     *redis.RedisConn
	MongoCg   *MongoConnGroup
	RabbitMQP *rabbitMQ.MQConn
	RabbitMQC *rabbitMQ.MQConn
}

func (mcg *MongoConnGroup) SetDatabase(name string, db *mongo.Database) {
	mcg.Mu.Lock()
	defer mcg.Mu.Unlock()
	mcg.Databases[name] = db
}

func (mcg *MongoConnGroup) GetDatabase(name string) (*mongo.Database, error) {
	mcg.Mu.RLock()
	defer mcg.Mu.RUnlock()

	db, exists := mcg.Databases[name]
	if !exists || db == nil {
		return nil, fmt.Errorf("❌ MongoDB '%s' not available", name)
	}
	return db, nil
}
