package invoke

import (
	"context"
	"errors"

	mscheduler "github.com/jeffotoni/INCT-DD/os-scheduler/api/models/scheduler"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/fmts"
	z "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/glogs"
	mongoconn "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/mongo/conn"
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
			return nil, errors.New(fmts.ConcatStr("there was an error finding scheduler process - ", err.Error()))
		}
		return nil, errors.New(fmts.ConcatStr("unable to find scheduler process with trace ID: ", in.TraceID))
	}

	var sp mscheduler.SchedulerProcessDB
	if err := res.Decode(&sp); err != nil {
		if err != mongo.ErrNoDocuments {
			return nil, errors.New(fmts.ConcatStr("there was an error decoding scheduler process - ", err.Error()))
		}
		return nil, errors.New(fmts.ConcatStr("unable to decode scheduler process with trace ID: ", in.TraceID))
	}

	s, err := mscheduler.GetProcessStatus(sp.Status)
	if err != nil {
		return
	}
	return &s, nil
}
