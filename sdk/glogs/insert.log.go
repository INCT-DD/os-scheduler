package glogs

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/config"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/connects"
	mongosdk "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/mongo"
	mongoconn "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/mongo/conn"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type LogMongoDB struct {
	UUID      string                 `bson:"_id"`
	Timestamp time.Time              `bson:"timestamp"`
	Log       map[string]interface{} `bson:"log"`
}

func InsertLog(ctx context.Context, info map[string]interface{}) (err error) {
	mcg := &connects.MongoConnGroup{
		Databases: make(map[string]*mongo.Database), // instance MongoConnGroup
	}

	cDbLog := mongosdk.New(mongosdk.Config{
		Srv:       config.GLOGS_MONGO_SERVER,
		DbName:    config.GLOGS_MONGO_DB_NAME,
		Host:      config.GLOGS_MONGO_HOST,
		User:      config.GLOGS_MONGO_USER,
		Pass:      config.GLOGS_MONGO_PASS,
		Options:   config.GLOGS_MONGO_OPTIONS,
		TlsSecure: config.GLOGS_MONGO_TLS_SECURE,
	})
	go cDbLog.ConnectWithRetry(ctx, mcg)

	time.Sleep(time.Second * 3)

	mDBLog, err := mcg.GetDatabase(config.GLOGS_MONGO_DB_NAME)
	if err != nil {
		return err
	}

	if err := mongoconn.CheckConn(mDBLog); err != nil {
		return err
	}
	v, _ := info["level"]
	if v == nil {
		err = errors.New("log data is required")
		return
	}

	var lm LogMongoDB
	lm.UUID = uuid.NewString()
	lm.Timestamp = time.Now()
	lm.Log = info

	c := mDBLog.Collection(config.GLOGS_COLLECTION_NAME)
	_, err = c.InsertOne(
		ctx,
		lm,
		options.InsertOne(),
	)
	if err != nil {
		return
	}
	return
}
