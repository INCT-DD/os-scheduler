package spec

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	mspec "github.com/jeffotoni/goscheduler/api/models/spec"
	"github.com/jeffotoni/goscheduler/sdk/config"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	z "github.com/jeffotoni/goscheduler/sdk/glogs"
	rabbitMQ "github.com/jeffotoni/goscheduler/sdk/rabbitmq/v1"
	"github.com/jeffotoni/quick/glog"
	"go.mongodb.org/mongo-driver/mongo"
	"gopkg.in/yaml.v3"
)

func HandleSpecUpdate(ctx context.Context, zl z.Log, rmqP *rabbitMQ.MQConn, mDB *mongo.Database, traceID string) (err error) {
	logData := make(map[string]interface{})
	logData["trace_id"] = glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY)

	if len(traceID) == 0 {
		err = errors.New("spec trace ID is required and was not sent in queue")

		z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
		return
	}

	specData, err := getSpec(ctx, mDB, traceID)
	if err != nil {
		z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
		return
	}

	if len(specData.TraceID) > 0 {
		logData["spec_trace_id"] = specData.TraceID

		err = CreateServiceDataYaml(specData)
		if err != nil {
			err1 := setStatusError(ctx, mDB, specData.TraceID, mspec.SPEC_STATUS_ERROR, err.Error())
			if err1 != nil {
				z.Error(zl, z.LogData{Msg: err1.Error(), OtherData: logData})
				return err1
			}

			z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
			return err
		}
	}
	return nil
}

func CreateServiceDataYaml(sp *mspec.SpecDB) (err error) {
	filename := fmts.ConcatStr("client/", sp.TraceID, "/service.metadata.yaml")

	dir := filepath.Dir(filename)
	err = os.MkdirAll(dir, 0755)
	if err != nil {
		err = errors.New(fmts.ConcatStr("failed to create directory for service.metadata.yaml: ", err.Error()))
		return
	}

	file, err := os.Create(filename)
	if err != nil {
		err = errors.New(fmts.ConcatStr("failed to create file service.metadata.yaml: ", err.Error()))
		return
	}
	defer file.Close()

	cfg := mspec.ServiceDataYaml{
		TraceID:   sp.TraceID,
		Name:      sp.Name,
		UpdatedAt: time.Now().Format("2006-01-02T15:04:05.000Z"),
	}

	yamlData, err := yaml.Marshal(&cfg)
	if err != nil {
		fmt.Printf("Error marshaling YAML: %v\n", err)
		return
	}

	_, err = file.WriteString(string(yamlData))
	if err != nil {
		err = errors.New(fmts.ConcatStr("failed to write to file service.metadata.yaml: ", err.Error()))
		return
	}
	return nil
}
