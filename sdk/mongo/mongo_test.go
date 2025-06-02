package mongo

import (
	"context"
	"testing"
	"time"

	connects "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/connects"
	"github.com/zeebo/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// docker run -d --name mongodb \
//   -p 27017:27017 \
//   -e MONGO_INITDB_ROOT_USERNAME=root \
//   -e MONGO_INITDB_ROOT_PASSWORD=password \
//   -v datastore:/data/db \
//   mongo:latest --bind_ip_all

func TestMongoDBConnection(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mcg := &connects.MongoConnGroup{
		Databases: make(map[string]*mongo.Database), // instance MongoConnGroup
	}

	mongoDB := New(Config{
		Srv:     "mongodb",
		DbName:  "goscheduler",
		Host:    "localhost:27017",
		User:    "root",
		Pass:    "password",
		Options: "retryWrites=true&w=majority&authSource=admin&ssl=false",
	})

	go mongoDB.ConnectWithRetry(ctx, mcg)
	time.Sleep(2 * time.Second)

	db, err := mcg.GetDatabase(mongoDB.config.DbName)
	assert.NoError(t, err)
	assert.NotNil(t, db)
	err = mongoDB.Close(ctx)
	assert.NoError(t, err)
}

func TestMongoDBInsertOne(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mcg := &connects.MongoConnGroup{
		Databases: make(map[string]*mongo.Database),
	}

	mongoDB := New(Config{
		Srv:     "mongodb",
		DbName:  "goscheduler",
		Host:    "localhost:27017",
		User:    "root",
		Pass:    "password",
		Options: "retryWrites=true&w=majority&authSource=admin&ssl=false",
	})

	go mongoDB.ConnectWithRetry(ctx, mcg)
	time.Sleep(2 * time.Second)

	db, err := mcg.GetDatabase(mongoDB.config.DbName)
	assert.NoError(t, err)
	assert.NotNil(t, db)

	coll := db.Collection("test_items")

	// Documento para inserção
	doc := bson.M{"_id": "12345", "name": "test item", "value": 42}

	_, err = coll.InsertOne(ctx, doc)
	assert.NoError(t, err)
}

func TestMongoDBFindOne(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mcg := &connects.MongoConnGroup{
		Databases: make(map[string]*mongo.Database),
	}

	mongoDB := New(Config{
		Srv:     "mongodb",
		DbName:  "goscheduler",
		Host:    "localhost:27017",
		User:    "root",
		Pass:    "password",
		Options: "retryWrites=true&w=majority&authSource=admin&ssl=false",
	})

	go mongoDB.ConnectWithRetry(ctx, mcg)
	time.Sleep(2 * time.Second)

	db, err := mcg.GetDatabase(mongoDB.config.DbName)
	assert.NoError(t, err)

	coll := db.Collection("test_items")

	var result bson.M
	err = coll.FindOne(ctx, bson.M{"_id": "12345"}).Decode(&result)
	assert.NoError(t, err)
	assert.Equal(t, "test item", result["name"])
	assert.Equal(t, int32(42), result["value"])
}

func TestMongoDBDeleteOne(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mcg := &connects.MongoConnGroup{
		Databases: make(map[string]*mongo.Database),
	}

	mongoDB := New(Config{
		Srv:     "mongodb",
		DbName:  "goscheduler",
		Host:    "localhost:27017",
		User:    "root",
		Pass:    "password",
		Options: "retryWrites=true&w=majority&authSource=admin&ssl=false",
	})

	go mongoDB.ConnectWithRetry(ctx, mcg)
	time.Sleep(2 * time.Second)

	db, err := mcg.GetDatabase(mongoDB.config.DbName)
	assert.NoError(t, err)

	coll := db.Collection("test_items")

	res, err := coll.DeleteOne(ctx, bson.M{"_id": "12345"})
	assert.NoError(t, err)
	assert.Equal(t, int64(1), res.DeletedCount)
}
