package spec

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	mspec "github.com/jeffotoni/INCT-DD/os-scheduler/api/models/spec"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/config"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/fmts"
	mongoconn "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/mongo/conn"
	"github.com/jeffotoni/quick/glog"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func DeleteSpec(ctx context.Context, mongoMain *mongo.Database, in mspec.DeleteSpecIn) error {
	if err := mongoconn.CheckConn(mongoMain); err != nil {
		return err
	}

	objCheck, err := getSpec(ctx, mongoMain, in.TraceID)
	if err != nil {
		return err
	}
	if objCheck == nil {
		return nil
	}

	err = createSpecDelLog(ctx, mongoMain, *objCheck)
	if err != nil {
		return err
	}

	err = removeSpec(ctx, mongoMain, objCheck.UUID)
	if err != nil {
		return err
	}
	return nil
}

func getSpec(ctx context.Context, mongoMain *mongo.Database, traceID string) (*mspec.SpecDB, error) {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	res := c.FindOne(
		ctx,
		bson.D{{"trace_id", traceID}},
	)
	err := res.Err()
	if err != nil {
		if err != mongo.ErrNoDocuments {
			return nil, errors.New(fmts.ConcatStr("unable to find spec data - ", err.Error()))
		}
		return nil, nil
	}

	var objCheck mspec.SpecDB
	err = res.Decode(&objCheck)
	if err != nil {
		if err != mongo.ErrNoDocuments {
			return nil, errors.New(fmts.ConcatStr("unable to decode spec data - ", err.Error()))
		}
		return nil, nil
	}
	return &objCheck, nil
}

func createSpecDelLog(ctx context.Context, mongoMain *mongo.Database, objCheck mspec.SpecDB) error {
	c := mongoMain.Collection(mspec.SPEC_DEL_MONGO_DB_COLLECTION)

	objUUID := uuid.NewString()

	objDBdel := mspec.SpecDBDel{
		UUID:      objUUID,
		TraceID:   glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
		DeletedAt: time.Now(),
		Data:      objCheck,
	}

	_, err := c.InsertOne(ctx, objDBdel)
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to save spec deletion log - ", err.Error()))
	}
	return nil
}

func removeSpec(ctx context.Context, mongoMain *mongo.Database, objUUID string) error {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	_, err := c.DeleteOne(ctx, bson.M{"_id": objUUID})
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to delete spec by UUID - ", err.Error()))
	}
	return nil
}
