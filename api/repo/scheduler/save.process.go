package invoke

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	mscheduler "github.com/jeffotoni/goscheduler/api/models/scheduler"
	"github.com/jeffotoni/goscheduler/sdk/config"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	z "github.com/jeffotoni/goscheduler/sdk/glogs"
	mongoconn "github.com/jeffotoni/goscheduler/sdk/mongo/conn"
	"github.com/jeffotoni/goscheduler/sdk/utils"
	"github.com/jeffotoni/quick/glog"
	"go.mongodb.org/mongo-driver/mongo"
)

func SaveProcess(ctx context.Context, zl z.Log, mongoMain *mongo.Database, in mscheduler.SchedulerProcessReq) (sp *mscheduler.SchedulerProcessDB, err error) {
	if err := mongoconn.CheckConn(mongoMain); err != nil {
		return nil, err
	}

	spStatus, err := mscheduler.GetProcessStatus(mscheduler.SCHEDULER_PROCESS_STATUS_WAITING)
	if err != nil {
		return nil, err
	}

	sp = &mscheduler.SchedulerProcessDB{
		UUID:      uuid.NewString(),
		TraceID:   glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
		Timestamp: time.Now(),
		Status:    spStatus,
	}

	if in.Service != nil {
		sp.Service = utils.SanitizeClientName(*in.Service)
	}

	if in.Method != nil {
		sp.Method = *in.Method
	}

	if in.Endpoint != nil {
		sp.Endpoint = *in.Endpoint
	}

	if in.Headers != nil {
		sp.Headers = *in.Headers
	}

	if in.QueryParams != nil {
		sp.QueryParams = *in.QueryParams
	}

	if in.UrlParams != nil {
		sp.UrlParams = *in.UrlParams
	}

	if in.ReqBody != nil {
		sp.ReqBody = *in.ReqBody
	}

	c := mongoMain.Collection(mscheduler.SCHEDULER_PROCESS_MONGO_DB_COLLECTION)
	_, err = c.InsertOne(ctx, sp)
	if err != nil {
		return nil, errors.New(fmts.ConcatStr("unable to create scheduler process - ", err.Error()))
	}
	return sp, nil
}
