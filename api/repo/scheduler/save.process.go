package invoke

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	mscheduler "github.com/jeffotoni/INCT-DD/os-scheduler/api/models/scheduler"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/config"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/fmts"
	z "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/glogs"
	mongoconn "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/mongo/conn"
	"github.com/jeffotoni/quick/glog"
	"go.mongodb.org/mongo-driver/mongo"
)

func SaveProcess(ctx context.Context, zl z.Log, mongoMain *mongo.Database, data map[string]interface{}) (sp *mscheduler.SchedulerProcessDB, err error) {
	if err := mongoconn.CheckConn(mongoMain); err != nil {
		return nil, err
	}

	sp = &mscheduler.SchedulerProcessDB{
		UUID:      uuid.NewString(),
		TraceID:   glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
		Timestamp: time.Now(),
		Status:    mscheduler.SCHEDULER_PROCESS_STATUS_WAITING,
		Data:      data,
	}

	c := mongoMain.Collection(mscheduler.SCHEDULER_PROCESS_MONGO_DB_COLLECTION)
	_, err = c.InsertOne(ctx, sp)
	if err != nil {
		return nil, errors.New(fmts.ConcatStr("unable to create scheduler process - ", err.Error()))
	}
	return sp, nil
}
