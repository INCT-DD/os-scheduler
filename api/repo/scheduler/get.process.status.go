package invoke

import (
	"context"
	"errors"

	mscheduler "github.com/jeffotoni/goscheduler/api/models/scheduler"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	z "github.com/jeffotoni/goscheduler/sdk/glogs"
	mongoconn "github.com/jeffotoni/goscheduler/sdk/mongo/conn"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetProcessStatus(ctx context.Context, zl z.Log, mongoMain *mongo.Database, in mscheduler.SchedulerProcessGetOneIn) (status *mscheduler.SchedulerProcessStatus, err error) {
	if err := mongoconn.CheckConn(mongoMain); err != nil {
		return nil, err
	}

	c := mongoMain.Collection(mscheduler.SCHEDULER_PROCESS_MONGO_DB_COLLECTION)
	res := c.FindOne(ctx, bson.M{"trace_id": in.TraceID})
	if err := res.Err(); err != nil {
		if err != mongo.ErrNoDocuments {
			return nil, errors.New(fmts.ConcatStr("there was an error finding scheduler process status - ", err.Error()))
		}
		return nil, errors.New(fmts.ConcatStr("unable to find scheduler process status with trace ID: ", in.TraceID))
	}

	var sp mscheduler.SchedulerProcessDB
	if err := res.Decode(&sp); err != nil {
		if err != mongo.ErrNoDocuments {
			return nil, errors.New(fmts.ConcatStr("there was an error decoding scheduler process status - ", err.Error()))
		}
		return nil, errors.New(fmts.ConcatStr("unable to decode scheduler process status with trace ID: ", in.TraceID))
	}
	return &sp.Status, nil
}
