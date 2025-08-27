package spec

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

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

func HandleSpec(ctx context.Context, zl z.Log, rmqP *rabbitMQ.MQConn, mDB *mongo.Database, traceID string) (err error) {
	logData := make(map[string]interface{})
	logData["trace_id"] = glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY)

	if len(traceID) == 0 {
		err = errors.New("spec trace ID is required and was not sent in queue")

		z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
		return
	}

	// In progress
	err = setStatus(ctx, mDB, traceID, mspec.SPEC_STATUS_IN_PROGRESS)
	if err != nil {
		z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
		return err
	}

	specData, err := getSpec(ctx, mDB, traceID)
	if err != nil {
		z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
		return
	}

	if len(specData.TraceID) > 0 {
		logData["spec_trace_id"] = specData.TraceID

		outSpec, err := createYaml(specData.TraceID, specData.Spec)
		if err != nil {
			err1 := setStatusError(ctx, mDB, specData.TraceID, mspec.SPEC_STATUS_ERROR, err.Error())
			if err1 != nil {
				z.Error(zl, z.LogData{Msg: err1.Error(), OtherData: logData})
				return err1
			}

			z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
			return err
		}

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

		// Ready YAML
		err = setStatus(ctx, mDB, specData.TraceID, mspec.SPEC_STATUS_READY_YAML)
		if err != nil {
			z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
			return err
		}

		_, err = generateClient(specData.TraceID)
		if err != nil {
			err1 := setStatusError(ctx, mDB, specData.TraceID, mspec.SPEC_STATUS_ERROR, err.Error())
			if err1 != nil {
				z.Error(zl, z.LogData{Msg: err1.Error(), OtherData: logData})
				return err1
			}

			z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
			return err
		}

		// Ready client
		err = updateSpecClient(ctx, mDB, specData.TraceID, outSpec)
		if err != nil {
			err1 := setStatusError(ctx, mDB, specData.TraceID, mspec.SPEC_STATUS_ERROR, err.Error())
			if err1 != nil {
				z.Error(zl, z.LogData{Msg: err1.Error(), OtherData: logData})
				return err1
			}

			z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
			return err
		}

		go publishSpecGenerated(ctx, zl, rmqP, specData.TraceID)
	}
	return nil
}

func getSpec(ctx context.Context, mongoMain *mongo.Database, traceID string) (*mspec.SpecDB, error) {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	res := c.FindOne(ctx, bson.M{"trace_id": traceID})
	if err := res.Err(); err != nil {
		return nil, errors.New(fmts.ConcatStr("unable to find spec with trace ID: ", traceID))
	}

	var sp mspec.SpecDB
	if err := res.Decode(&sp); err != nil {
		return nil, errors.New(fmts.ConcatStr("unable to decode spec with trace ID: ", traceID))
	}
	return &sp, nil
}

func setStatus(ctx context.Context, mongoMain *mongo.Database, traceID, status string) error {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	specStatus, err := mspec.GetSpecStatus(status)
	if err != nil {
		return err
	}

	_, err = c.UpdateOne(
		ctx,
		bson.D{
			{"trace_id", traceID},
		},
		bson.D{{"$set", bson.D{
			{"status", specStatus},
			{"updated_at", time.Now()},
		}}},
		options.Update(),
	)
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to update spec by trace ID: ", traceID, " - ", err.Error()))
	}
	return nil
}

func setStatusError(ctx context.Context, mongoMain *mongo.Database, traceID, status, errorMsg string) error {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	specStatus, err := mspec.GetSpecStatus(status)
	if err != nil {
		return err
	}

	if len(errorMsg) > 0 {
		specStatus.Error = errorMsg
	}

	_, err = c.UpdateOne(
		ctx,
		bson.D{
			{"trace_id", traceID},
		},
		bson.D{{"$set", bson.D{
			{"status", specStatus},
			{"updated_at", time.Now()},
		}}},
		options.Update(),
	)
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to update spec by trace ID: ", traceID, " - ", err.Error()))
	}
	return nil
}

func createYaml(traceID, spec string) (parsed map[string]interface{}, err error) {
	specRaw, err := crypt.Decode64String(spec)
	if err != nil {
		return
	}

	filename := fmts.ConcatStr("client/", traceID, "/spec.yaml")

	dir := filepath.Dir(filename)
	err = os.MkdirAll(dir, 0755)
	if err != nil {
		err = errors.New(fmts.ConcatStr("failed to create directory: ", err.Error()))
		return
	}

	file, err := os.Create(filename)
	if err != nil {
		err = errors.New(fmts.ConcatStr("failed to create file: ", err.Error()))
		return
	}
	defer file.Close()

	_, err = file.WriteString(specRaw)
	if err != nil {
		err = errors.New(fmts.ConcatStr("failed to write to file: ", err.Error()))
		return
	}

	cmd := exec.Command(config.PYTHON_VERSION, "python/get_data_spec.py", filename)
	output, err := cmd.CombinedOutput()
	if err != nil {
		err = errors.New(fmts.ConcatStr("failed to execute python/get_data_spec.py script: ", err.Error(), " - ", string(output)))
		return
	}

	err = json.Unmarshal(output, &parsed)
	if err != nil {
		err = errors.New(fmts.ConcatStr("unable to unmarshal JSON: ", err.Error(), " - ", string(output)))
		return
	}
	return parsed, nil
}

func generateClient(traceID string) (parsed interface{}, err error) {
	javaFilePath := config.OPENAPI_GENERATOR_JAVA_PATH
	specPath := fmts.ConcatStr("client/", traceID, "/spec.yaml")
	destPath := fmts.ConcatStr("client/", traceID, "/go_client")

	cmd := exec.Command(
		"java", "-jar", javaFilePath, "generate",
		"-i", specPath,
		"-g", "go",
		"-o", destPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		err = errors.New(fmts.ConcatStr("failed to execute openapi-generator-cli.jar script: ", err.Error(), " - ", string(output)))
		return
	}
	return output, nil
}

func updateSpecClient(ctx context.Context, mDB *mongo.Database, traceID string, client map[string]interface{}) (err error) {
	c := mDB.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	specStatus, err := mspec.GetSpecStatus(mspec.SPEC_STATUS_READY_CLIENT)
	if err != nil {
		return err
	}

	_, err = c.UpdateOne(
		ctx,
		bson.D{
			{"trace_id", traceID},
		},
		bson.D{{"$set", bson.D{
			{"client", client},
			{"status", specStatus},
			{"updated_at", time.Now()},
		}}},
		options.Update(),
	)
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to update spec and set status by trace ID: ", traceID, " - ", err.Error()))
	}
	return
}

func publishSpecGenerated(ctx context.Context, zl z.Log, rmqP *rabbitMQ.MQConn, traceID string) {
	data := map[string]interface{}{
		"trace_id":      glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY),
		"spec_trace_id": traceID,
	}
	if err := rmqP.CheckConn(); err != nil {
		z.Error(zl, z.LogData{
			Msg:       err.Error(),
			OtherData: data,
		})
		return
	}

	msg := m.QueueMsg{
		TraceID:   traceID,
		Type:      m.QUEUE_MSG_TYPE_SPEC_CLIENT_GENERATED,
		Timestamp: time.Now(),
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
