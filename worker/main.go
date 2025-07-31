package main

import (
	"context"

	"github.com/jeffotoni/goscheduler/sdk/config"
	connects "github.com/jeffotoni/goscheduler/sdk/connects"
	mongosdk "github.com/jeffotoni/goscheduler/sdk/mongo"
	rabbitMQ "github.com/jeffotoni/goscheduler/sdk/rabbitmq/v1"
	redis "github.com/jeffotoni/goscheduler/sdk/redis/v2"
	workerconfig "github.com/jeffotoni/goscheduler/worker/config"
	schedulerprocess "github.com/jeffotoni/goscheduler/worker/scheduler.process"
	"github.com/jeffotoni/quick"
	"go.mongodb.org/mongo-driver/mongo"
)

func main() {
	// Start API
	q := quick.New(quick.Config{
		NoBanner: !config.GLOGS_WRITE_STDOUT,
	})

	ctx := context.Background()

	mcg := &connects.MongoConnGroup{
		Databases: make(map[string]*mongo.Database), // instance MongoConnGroup
	}

	cDb := mongosdk.New(mongosdk.Config{
		Srv:       config.MAIN_MONGO_SERVER,
		DbName:    config.MAIN_MONGO_DB_NAME,
		Host:      config.MAIN_MONGO_HOST,
		User:      config.MAIN_MONGO_USER,
		Pass:      config.MAIN_MONGO_PASS,
		Options:   config.MAIN_MONGO_OPTIONS,
		TlsSecure: config.MAIN_MONGO_TLS_SECURE,
		ShowLogs:  config.GLOGS_WRITE_STDOUT,
		IsDocker:  config.ENVIRONMENT_IS_DOCKER,
	})
	go cDb.ConnectWithRetry(ctx, mcg)

	rd := redis.New(
		config.REDIS_ADDR,
		config.REDIS_PASSWORD,
		config.REDIS_DB,
		config.REDIS_POOL,
		config.GLOGS_WRITE_STDOUT,
		config.ENVIRONMENT_IS_DOCKER,
	)
	go rd.ConnectWithRetry(ctx)

	rmqC := rabbitMQ.New(config.GLOGS_WRITE_STDOUT, config.ENVIRONMENT_IS_DOCKER)
	go rmqC.ConnectWithRetry(ctx)

	rmqP := rabbitMQ.New(config.GLOGS_WRITE_STDOUT, config.ENVIRONMENT_IS_DOCKER)
	go rmqP.ConnectWithRetry(ctx)

	sConn := &connects.HConn{
		MongoCg:   mcg,
		RabbitMQC: rmqC,
		RabbitMQP: rmqP,
		Redis:     rd,
	}

	orderHandler := &schedulerprocess.OrderConsumer{
		HConn: sConn,
	}

	workers := 5 // Define 5 workers concurrent
	go rmqC.Consumer(ctx, config.RABBITMQ_QUEUE_NAME, config.RABBITMQ_CONSUMER_TAG, workers, orderHandler)

	q.Get("/v1/worker/ping", func(c *quick.Ctx) error {
		c.Set("Content-Type", "application/json")
		return c.Status(quick.StatusOK).JSON(quick.M{
			"pong": "🏓 worker",
		})
	})

	q.Listen(workerconfig.HTTP_PORT)
}
