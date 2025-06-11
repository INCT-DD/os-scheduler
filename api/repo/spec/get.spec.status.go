package spec

import (
	"context"
	"errors"

	mspec "github.com/jeffotoni/goscheduler/api/models/spec"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	mongoconn "github.com/jeffotoni/goscheduler/sdk/mongo/conn"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetSpecStatus(ctx context.Context, mongoMain *mongo.Database, in mspec.GetSpecStatusIn) (status *mspec.SpecStatus, err error) {
	if err := mongoconn.CheckConn(mongoMain); err != nil {
		return nil, err
	}

	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)
	res := c.FindOne(ctx, bson.M{"trace_id": in.TraceID})
	if err := res.Err(); err != nil {
		if err != mongo.ErrNoDocuments {
			return nil, errors.New(fmts.ConcatStr("there was an error finding spec status - ", err.Error()))
		}
		return nil, errors.New(fmts.ConcatStr("unable to find spec status with trace ID: ", in.TraceID))
	}

	var sp mspec.SpecDB
	if err := res.Decode(&sp); err != nil {
		if err != mongo.ErrNoDocuments {
			return nil, errors.New(fmts.ConcatStr("there was an error decoding spec status - ", err.Error()))
		}
		return nil, errors.New(fmts.ConcatStr("unable to decode spec status with trace ID: ", in.TraceID))
	}
	return &sp.Status, nil
}
