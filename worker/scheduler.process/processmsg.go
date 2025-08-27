package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jeffotoni/goscheduler/sdk/config"
	connects "github.com/jeffotoni/goscheduler/sdk/connects"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	z "github.com/jeffotoni/goscheduler/sdk/glogs"
	m "github.com/jeffotoni/goscheduler/worker/models"
	rscheduler "github.com/jeffotoni/goscheduler/worker/repo/scheduler.process"
	rspec "github.com/jeffotoni/goscheduler/worker/repo/spec"
	"github.com/jeffotoni/quick/glog"
	"github.com/jeffotoni/quick/rand"
	"github.com/rabbitmq/amqp091-go"
)

type OrderConsumer struct {
	ID string
	*connects.HConn
}

// This name is mandatory and is from the rabbitMQ interface
func (o *OrderConsumer) ProcessMessage(msg amqp091.Delivery) error {
	handler := "func (o *OrderConsumer) ProcessMessage(msg amqp091.Delivery)"
	service := "worker/scheduler.process"

	traceID, ctx, cancel := getTraceId(config.API_HEADER_TRACE_ID_KEY)
	defer cancel()

	zl := z.New(handler, service, traceID, nil)

	var jQ m.QueueMsg
	err := json.Unmarshal([]byte(msg.Body), &jQ)
	if err != nil {
		err = fmt.Errorf("⚠️ Error scheduler process queue data is not valid: %v", err)
		z.Error(zl, z.LogData{
			Msg: err.Error(),
			OtherData: map[string]interface{}{
				"scheduler_process": jQ,
				"trace_id":          traceID,
			},
		})
		return err
	}

	mDB, err := o.MongoCg.GetDatabase(config.MAIN_MONGO_DB_NAME)
	if err != nil {
		z.Error(zl, z.LogData{
			Msg: err.Error(),
			OtherData: map[string]interface{}{
				"scheduler_process": jQ,
				"trace_id":          traceID,
			},
		})
		return err
	}

	zl.TraceID = jQ.TraceID
	zl.QueueMsgBody = string(msg.Body)

	switch jQ.Type {
	case m.QUEUE_MSG_TYPE_SPEC:
		err = rspec.HandleSpec(ctx, zl, o.RabbitMQP, mDB, jQ.TraceID)
		if err != nil {
			return nil
		}
	case m.QUEUE_MSG_TYPE_SPEC_UPDATE:
		err = rspec.HandleSpecUpdate(ctx, zl, o.RabbitMQP, mDB, jQ.TraceID)
		if err != nil {
			return nil
		}
	case m.QUEUE_MSG_TYPE_SPEC_CLIENT_GENERATED:
		err = rspec.HandleSpecClientGenerated(ctx, zl, mDB, jQ.TraceID)
		if err != nil {
			return nil
		}
	case m.QUEUE_MSG_TYPE_SCHEDULER_PROCESS:
		err = rscheduler.HandleSchedulerProcess(ctx, zl, o.RabbitMQP, mDB, o.Redis, jQ.TraceID)
		if err != nil {
			return nil
		}
	case m.QUEUE_MSG_TYPE_SCHEDULER_PROCESS_RESPONSE:
		err = rscheduler.HandleSchedulerProcessResponse(ctx, zl, mDB, jQ.TraceID, jQ.Data)
		if err != nil {
			return nil
		}
	default:
		err = errors.New(fmts.ConcatStr("invalid 'Type' for queue message: ", jQ.Type))

		z.Error(zl, z.LogData{
			Msg: err.Error(),
			OtherData: map[string]interface{}{
				"scheduler_process": jQ,
				"trace_id":          traceID,
			},
		})
		return err
	}

	return nil
}

func getTraceId(key string) (traceID string, ctx context.Context, cancel context.CancelFunc) {
	traceID = rand.TraceID()

	ctx, cancel = glog.CreateCtx().
		Set(key, traceID).
		Build()
	return
}
