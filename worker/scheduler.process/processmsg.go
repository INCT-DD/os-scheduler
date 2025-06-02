package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	mscheduler "github.com/jeffotoni/INCT-DD/os-scheduler/api/models/scheduler"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/config"
	connects "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/connects"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/fmts"
	z "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/glogs"
	"github.com/jeffotoni/quick/glog"
	"github.com/jeffotoni/quick/rand"
	"github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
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

	var jQ mscheduler.SchedulerProcess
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

	fmt.Println("Consumer message with ID: ", jQ.TraceID)
	fmt.Println("Data: ", string(msg.Body))

	if len(jQ.TraceID) > 0 {
		err = setStatus(ctx, mDB, jQ.TraceID, mscheduler.SCHEDULER_PROCESS_STATUS_IN_PROGRESS)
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
	}

	if err := msg.Ack(false); err != nil {
		err = fmt.Errorf("⚠️ Error acknowledging message: %v", err)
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

func setStatus(ctx context.Context, mongoMain *mongo.Database, traceID, status string) error {
	c := mongoMain.Collection(mscheduler.SCHEDULER_PROCESS_MONGO_DB_COLLECTION)

	_, err := c.UpdateOne(
		ctx,
		bson.D{
			{"trace_id", traceID},
		},
		bson.D{{"$set", bson.D{
			{"status", status},
			{"updated_at", time.Now()},
		}}},
		options.Update(),
	)
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to update scheduler process by trace ID: ", traceID, " - ", err.Error()))
	}
	return nil
}
