package invoke

import (
	"context"
	"encoding/json"
	"errors"

	mscheduler "github.com/jeffotoni/goscheduler/api/models/scheduler"
	"github.com/jeffotoni/goscheduler/sdk/crypt"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	z "github.com/jeffotoni/goscheduler/sdk/glogs"
	mongoconn "github.com/jeffotoni/goscheduler/sdk/mongo/conn"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetProcessResponse(ctx context.Context, zl z.Log, mongoMain *mongo.Database, in mscheduler.SchedulerProcessGetOneIn) (response *interface{}, err error) {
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

	if len(sp.Response) == 0 && len(sp.Status.Error) > 0 && len(sp.Status.Message) > 0 {
		respMap := map[string]interface{}{
			"error":   sp.Status.Error,
			"message": sp.Status.Message,
		}
		var resp interface{}
		resp = respMap
		return &resp, nil
	}

	resp, err := crypt.Decode64String(sp.Response)
	if err != nil {
		return nil, errors.New(fmts.ConcatStr("unable to decode response from scheduler process with trace ID: ", in.TraceID))
	}

	err = json.Unmarshal([]byte(resp), &response)
	if err != nil {
		return nil, errors.New(fmts.ConcatStr("unable to unmarshal response from scheduler process with trace ID: ", in.TraceID))
	}

	return response, nil
}
