package main

import (
	"context"

	apiconfig "github.com/jeffotoni/INCT-DD/os-scheduler/api/config"
	route "github.com/jeffotoni/INCT-DD/os-scheduler/api/handlers"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/config"
	connects "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/connects"
	mongosdk "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/mongo"
	rabbitMQ "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/rabbitmq/v1"
	redis "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/redis/v2"
	"github.com/jeffotoni/quick"
	"go.mongodb.org/mongo-driver/mongo"
)

func main() {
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

	rmqP := rabbitMQ.New(config.GLOGS_WRITE_STDOUT, config.ENVIRONMENT_IS_DOCKER)
	go rmqP.ConnectWithRetry(ctx)

	sConn := &connects.HConn{
		MongoCg:   mcg,
		RabbitMQP: rmqP,
		Redis:     rd,
	}

	// Start API
	app := quick.New(quick.Config{
		NoBanner:    !config.GLOGS_WRITE_STDOUT,
		MaxBodySize: 20 * 1024 * 1024,
	})

	route.AllRoutes(app, sConn)

	app.Listen(apiconfig.HTTP_PORT)
}
