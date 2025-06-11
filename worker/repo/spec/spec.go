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
	"github.com/jeffotoni/quick/glog"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func HandleSpec(ctx context.Context, zl z.Log, mDB *mongo.Database, traceID string) (err error) {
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

		err = setStatus(ctx, mDB, specData.TraceID, mspec.SPEC_STATUS_IN_PROGRESS)
		if err != nil {
			z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
			return err
		}

		out, err := generateClient(specData.Name, specData.Spec)
		if err != nil {
			err1 := setStatusError(ctx, mDB, specData.TraceID, mspec.SPEC_STATUS_ERROR, err.Error())
			if err1 != nil {
				z.Error(zl, z.LogData{Msg: err1.Error(), OtherData: logData})
				return err1
			}

			z.Error(zl, z.LogData{Msg: err.Error(), OtherData: logData})
			return err
		}

		err = updateSpecClient(ctx, mDB, specData.TraceID, out)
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

func generateClient(name, spec string) (parsed map[string]interface{}, err error) {
	specRaw, err := crypt.Decode64String(spec)
	if err != nil {
		return
	}

	filename := fmts.ConcatStr("client/", name, "/spec.yaml")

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

	cmd := exec.Command(config.PYTHON_VERSION, "python/generate_client.py", filename)
	output, err := cmd.CombinedOutput()
	if err != nil {
		err = errors.New(fmts.ConcatStr("failed to execute the script: ", err.Error(), " - ", string(output)))
		return
	}

	err = json.Unmarshal(output, &parsed)
	if err != nil {
		err = errors.New(fmts.ConcatStr("unable to unmarshal JSON: ", err.Error(), " - ", string(output)))
		return
	}
	return parsed, nil
}

func updateSpecClient(ctx context.Context, mDB *mongo.Database, traceID string, client map[string]interface{}) (err error) {
	c := mDB.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	specStatus, err := mspec.GetSpecStatus(mspec.SPEC_STATUS_READY)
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
