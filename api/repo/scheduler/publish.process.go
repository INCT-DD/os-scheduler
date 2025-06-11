package invoke

import (
	"context"
	"encoding/json"
	"time"

	mscheduler "github.com/jeffotoni/goscheduler/api/models/scheduler"
	"github.com/jeffotoni/goscheduler/sdk/config"
	z "github.com/jeffotoni/goscheduler/sdk/glogs"
	rabbitMQ "github.com/jeffotoni/goscheduler/sdk/rabbitmq/v1"
	mqueue "github.com/jeffotoni/goscheduler/worker/models"
	"github.com/jeffotoni/quick/glog"
)

func PublishProcess(ctx context.Context, zl z.Log, rmqP *rabbitMQ.MQConn, data *mscheduler.SchedulerProcessDB) {
	if err := rmqP.CheckConn(); err != nil {
		z.Error(zl, z.LogData{
			Msg:       err.Error(),
			OtherData: data,
		})
		return
	}

	sp := mscheduler.SchedulerProcess{
		TraceID:   glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
		Type:      mqueue.QUEUE_MSG_TYPE_SCHEDULER_PROCESS,
		Timestamp: time.Now(),
	}

	spB, err := json.Marshal(&sp)
	if err != nil {
		z.Error(zl, z.LogData{
			Msg:       err.Error(),
			OtherData: data,
		})
		return
	}

	err = rmqP.Publish(config.RABBITMQ_QUEUE_NAME, string(spB))
	if err != nil {
		z.Error(zl, z.LogData{
			Msg:       err.Error(),
			OtherData: data,
		})
		return
	}
}
