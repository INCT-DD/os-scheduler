package spec

import (
	"context"
	"encoding/json"
	"time"

	mspec "github.com/jeffotoni/goscheduler/api/models/spec"
	"github.com/jeffotoni/goscheduler/sdk/config"
	z "github.com/jeffotoni/goscheduler/sdk/glogs"
	rabbitMQ "github.com/jeffotoni/goscheduler/sdk/rabbitmq/v1"
	mqueue "github.com/jeffotoni/goscheduler/worker/models"
	"github.com/jeffotoni/quick/glog"
)

func PublishSpecUpdate(ctx context.Context, zl z.Log, rmqP *rabbitMQ.MQConn, traceID string) {
	if err := rmqP.CheckConn(); err != nil {
		z.Error(zl, z.LogData{
			Msg: err.Error(),
			OtherData: map[string]interface{}{
				"obj_trace_id": traceID,
				"trace_id":     glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
			},
		})
		return
	}

	msg := mspec.QueueMsg{
		TraceID:   traceID,
		Type:      mqueue.QUEUE_MSG_TYPE_SPEC_UPDATE,
		Timestamp: time.Now(),
	}

	msgB, err := json.Marshal(&msg)
	if err != nil {
		z.Error(zl, z.LogData{
			Msg: err.Error(),
			OtherData: map[string]interface{}{
				"obj_trace_id": traceID,
				"trace_id":     glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
			},
		})
		return
	}

	err = rmqP.Publish(config.RABBITMQ_QUEUE_NAME, string(msgB))
	if err != nil {
		z.Error(zl, z.LogData{
			Msg: err.Error(),
			OtherData: map[string]interface{}{
				"obj_trace_id": traceID,
				"trace_id":     glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
			},
		})
		return
	}
}
