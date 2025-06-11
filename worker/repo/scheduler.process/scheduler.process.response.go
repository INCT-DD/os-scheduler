package schedulerprocess

import (
	"context"
	"errors"
	"time"

	mscheduler "github.com/jeffotoni/goscheduler/api/models/scheduler"
	"github.com/jeffotoni/goscheduler/sdk/config"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	z "github.com/jeffotoni/goscheduler/sdk/glogs"
	"github.com/jeffotoni/quick/glog"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func HandleSchedulerProcessResponse(ctx context.Context, zl z.Log, mDB *mongo.Database, traceID string, data interface{}) (err error) {
	if len(traceID) == 0 {
		err = errors.New("scheduler process trace ID is required and was not sent in queue")

		z.Error(zl, z.LogData{
			Msg: err.Error(),
			OtherData: map[string]interface{}{
				"trace_id": glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
			},
		})
		return
	}

	sp, err := getSchedulerProcess(ctx, mDB, traceID)
	if err != nil {
		z.Error(zl, z.LogData{
			Msg: err.Error(),
			OtherData: map[string]interface{}{
				"scheduler_process_trace_id": traceID,
				"trace_id":                   glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
			},
		})
		return err
	}

	err = updateResponse(ctx, mDB, sp.TraceID, data)
	if err != nil {
		z.Error(zl, z.LogData{
			Msg: err.Error(),
			OtherData: map[string]interface{}{
				"scheduler_process_trace_id": sp.TraceID,
				"trace_id":                   glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
			},
		})
		return
	}
	return nil
}

func updateResponse(ctx context.Context, mongoMain *mongo.Database, traceID string, data interface{}) error {
	c := mongoMain.Collection(mscheduler.SCHEDULER_PROCESS_MONGO_DB_COLLECTION)

	_, err := c.UpdateOne(
		ctx,
		bson.D{
			{"trace_id", traceID},
		},
		bson.D{{"$set", bson.D{
			{"response", data},
			{"updated_at", time.Now()},
		}}},
		options.Update(),
	)
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to update scheduler process response by trace ID: ", traceID, " - ", err.Error()))
	}
	return nil
}
