package main

import (
	"context"

	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/config"
	connects "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/connects"
	mongosdk "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/mongo"
	rabbitMQ "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/rabbitmq/v1"
	workerconfig "github.com/jeffotoni/INCT-DD/os-scheduler/worker/config"
	schedulerprocess "github.com/jeffotoni/INCT-DD/os-scheduler/worker/scheduler.process"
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

	rmqC := rabbitMQ.New(config.GLOGS_WRITE_STDOUT, config.ENVIRONMENT_IS_DOCKER)
	go rmqC.ConnectWithRetry(ctx)

	sConn := &connects.HConn{
		MongoCg:   mcg,
		RabbitMQC: rmqC,
	}

	orderHandler := &schedulerprocess.OrderConsumer{
		HConn: sConn,
	}

	workers := 5 // Define 5 workers concurrent
	go rmqC.Consumer(ctx, config.RABBITMQ_QUEUE_NAME, config.RABBITMQ_CONSUMER_TAG, workers, orderHandler)

	q.Get("/v1/worker/ping", func(c *quick.Ctx) error {
		return c.Status(200).JSON(quick.M{
			"pong": "worker",
		})
	})

	q.Listen(workerconfig.HTTP_PORT)
}
