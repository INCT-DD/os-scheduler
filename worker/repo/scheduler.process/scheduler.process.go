package schedulerprocess

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"time"

	mscheduler "github.com/jeffotoni/goscheduler/api/models/scheduler"
	mspec "github.com/jeffotoni/goscheduler/api/models/spec"
	"github.com/jeffotoni/goscheduler/sdk/config"
	"github.com/jeffotoni/goscheduler/sdk/crypt"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	z "github.com/jeffotoni/goscheduler/sdk/glogs"
	rabbitMQ "github.com/jeffotoni/goscheduler/sdk/rabbitmq/v1"
	m "github.com/jeffotoni/goscheduler/worker/models"
	"github.com/jeffotoni/quick/glog"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func HandleSchedulerProcess(ctx context.Context, zl z.Log, rmqP *rabbitMQ.MQConn, mDB *mongo.Database, traceID string) (err error) {
	logData := make(map[string]interface{})
	logData["trace_id"] = glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY)
	logData["scheduler_process_trace_id"] = traceID

	if len(traceID) == 0 {
		err = errors.New("scheduler process trace ID is required and was not sent in queue")

		z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
		return
	}

	sp, err := getSchedulerProcess(ctx, mDB, traceID)
	if err != nil {
		z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
		return err
	}

	if len(sp.Service) == 0 {
		err = errors.New("field 'service' is required and it is missing in this scheduler process")

		z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
		return err
	}

	spec, err := getSpecByName(ctx, mDB, sp.Service)
	if err != nil {
		err1 := setStatusError(ctx, mDB, traceID, mscheduler.SCHEDULER_PROCESS_STATUS_ERROR, err.Error())
		if err1 != nil {
			z.Error(zl, z.LogData{Msg: err1.Error(), OtherData: logData})
			return err1
		}

		z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
		return err
	}

	logData["spec_trace_id"] = spec.TraceID

	if spec.Status.Status == mspec.SPEC_STATUS_SUCCESS {
		err = execCommand(ctx, zl, rmqP, sp, spec)
		if err != nil {
			err1 := setStatusError(ctx, mDB, traceID, mscheduler.SCHEDULER_PROCESS_STATUS_ERROR, err.Error())
			if err1 != nil {
				z.Error(zl, z.LogData{Msg: err1.Error(), OtherData: logData})
				return err1
			}

			z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
			return err
		}

		// Success
		err = setStatus(ctx, mDB, sp.TraceID, mscheduler.SCHEDULER_PROCESS_STATUS_SUCCESS)
		if err != nil {
			z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
			return
		}
		return
	} else {
		err := setStatusError(ctx, mDB, traceID, mscheduler.SCHEDULER_PROCESS_STATUS_ERROR, fmts.ConcatStr("The command could not be executed because the service requested (", sp.Service, ") is not available."))
		if err != nil {
			z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
			return err
		}
	}
	return nil
}

func getSchedulerProcess(ctx context.Context, mongoMain *mongo.Database, traceID string) (*mscheduler.SchedulerProcessDB, error) {
	c := mongoMain.Collection(mscheduler.SCHEDULER_PROCESS_MONGO_DB_COLLECTION)

	res := c.FindOne(ctx, bson.M{"trace_id": traceID})
	if err := res.Err(); err != nil {
		return nil, errors.New(fmts.ConcatStr("unable to find scheduler process with trace ID: ", traceID))
	}

	var sp mscheduler.SchedulerProcessDB
	if err := res.Decode(&sp); err != nil {
		return nil, errors.New(fmts.ConcatStr("unable to decode scheduler process with trace ID: ", traceID))
	}
	return &sp, nil
}

func getSpecByName(ctx context.Context, mongoMain *mongo.Database, name string) (*mspec.SpecDB, error) {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	res := c.FindOne(ctx, bson.M{"name": name})
	if err := res.Err(); err != nil {
		return nil, errors.New(fmts.ConcatStr("unable to find spec with name: ", name))
	}

	var sp mspec.SpecDB
	if err := res.Decode(&sp); err != nil {
		return nil, errors.New(fmts.ConcatStr("unable to decode spec with name: ", name))
	}
	return &sp, nil
}

func setStatus(ctx context.Context, mongoMain *mongo.Database, traceID, status string) error {
	c := mongoMain.Collection(mscheduler.SCHEDULER_PROCESS_MONGO_DB_COLLECTION)

	spStatus, err := mscheduler.GetProcessStatus(status)
	if err != nil {
		return err
	}

	_, err = c.UpdateOne(
		ctx,
		bson.D{
			{"trace_id", traceID},
		},
		bson.D{{"$set", bson.D{
			{"status", spStatus},
			{"updated_at", time.Now()},
		}}},
		options.Update(),
	)
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to update scheduler process by trace ID: ", traceID, " - ", err.Error()))
	}
	return nil
}

func setStatusError(ctx context.Context, mongoMain *mongo.Database, traceID, status, errorMsg string) error {
	c := mongoMain.Collection(mscheduler.SCHEDULER_PROCESS_MONGO_DB_COLLECTION)

	spStatus, err := mscheduler.GetProcessStatus(status)
	if err != nil {
		return err
	}

	if len(errorMsg) > 0 {
		spStatus.Error = errorMsg
	}

	_, err = c.UpdateOne(
		ctx,
		bson.D{
			{"trace_id", traceID},
		},
		bson.D{{"$set", bson.D{
			{"status", spStatus},
			{"updated_at", time.Now()},
		}}},
		options.Update(),
	)
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to update scheduler process by trace ID: ", traceID, " - ", err.Error()))
	}
	return nil
}

func execCommand(ctx context.Context, zl z.Log, rmqP *rabbitMQ.MQConn, schedulerProcess *mscheduler.SchedulerProcessDB, spec *mspec.SpecDB) (err error) {
	if len(spec.Client.Endpoints) == 0 {
		err = errors.New("spec client was not correctly configured, there are no endpoints")

		z.Error(zl, z.LogData{
			Msg: err.Error(),
			OtherData: map[string]interface{}{
				"scheduler_process_trace_id": schedulerProcess.TraceID,
				"spec_trace_id":              spec.TraceID,
				"trace_id":                   glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
			},
		})
		return
	}

	if len(schedulerProcess.Endpoint) == 0 {
		err = errors.New("endpoint is required and it was not sent in scheduler process")

		z.Error(zl, z.LogData{
			Msg: err.Error(),
			OtherData: map[string]interface{}{
				"scheduler_process_trace_id": schedulerProcess.TraceID,
				"spec_trace_id":              spec.TraceID,
				"trace_id":                   glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
			},
		})
		return
	}

	data := map[string]interface{}{
		"spec": map[string]interface{}{
			"method":       spec.Method,
			"headers_keys": spec.Headers,
			"headers":      spec.Client.Headers,
			"url":          spec.Client.URL,
			"endpoints":    spec.Client.Endpoints,
		},
		"scheduler_process": map[string]interface{}{
			"method":       schedulerProcess.Method,
			"endpoint":     schedulerProcess.Endpoint,
			"query_params": schedulerProcess.QueryParams,
			"url_params":   schedulerProcess.UrlParams,
			"req_body":     schedulerProcess.ReqBody,
		},
	}

	dataB, err := json.Marshal(&data)
	if err != nil {
		err = errors.New(fmts.ConcatStr("failed to marshal data for exec command: ", err.Error()))
		return
	}

	cmd := exec.Command(
		config.PYTHON_VERSION,
		"python/exec_command.py",
	)

	cmd.Stdin = bytes.NewReader(dataB)

	output, err := cmd.CombinedOutput()
	if err != nil {
		z.Error(zl, z.LogData{
			Msg: err.Error(),
			OtherData: map[string]interface{}{
				"scheduler_process_trace_id": schedulerProcess.TraceID,
				"spec_trace_id":              spec.TraceID,
				"trace_id":                   glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
				"log_error":                  string(output),
			},
		})

		err = errors.New(fmts.ConcatStr("failed to execute the script: ", err.Error(), " - ", string(output)))
		return
	}

	var parsed interface{}
	err = json.Unmarshal(output, &parsed)
	if err != nil {
		err = errors.New(fmts.ConcatStr("unable to unmarshal JSON: ", err.Error(), " - ", string(output)))
		return
	}

	go publishResponse(ctx, zl, rmqP, schedulerProcess.TraceID, parsed)

	return
}

func publishResponse(ctx context.Context, zl z.Log, rmqP *rabbitMQ.MQConn, traceID string, data interface{}) {
	if err := rmqP.CheckConn(); err != nil {
		z.Error(zl, z.LogData{
			Msg:       err.Error(),
			OtherData: data,
		})
		return
	}

	dataB, err := json.Marshal(&data)
	if err != nil {
		z.Error(zl, z.LogData{
			Msg:       err.Error(),
			OtherData: data,
		})
		return
	}

	data64 := crypt.Encode64String(string(dataB))

	msg := m.QueueMsg{
		TraceID:   traceID,
		Type:      m.QUEUE_MSG_TYPE_SCHEDULER_PROCESS_RESPONSE,
		Timestamp: time.Now(),
		Data:      data64,
	}

	msgB, err := json.Marshal(&msg)
	if err != nil {
		z.Error(zl, z.LogData{
			Msg:       err.Error(),
			OtherData: data,
		})
		return
	}

	err = rmqP.Publish(config.RABBITMQ_QUEUE_NAME, string(msgB))
	if err != nil {
		z.Error(zl, z.LogData{
			Msg:       err.Error(),
			OtherData: data,
		})
		return
	}
}
