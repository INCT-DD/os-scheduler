package spec

import (
	"context"
	"errors"
	"time"

	mspec "github.com/jeffotoni/goscheduler/api/models/spec"
	"github.com/jeffotoni/goscheduler/sdk/crypt"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	mongoconn "github.com/jeffotoni/goscheduler/sdk/mongo/conn"
	"github.com/jeffotoni/goscheduler/sdk/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func UpdateSpec(ctx context.Context, mongoMain *mongo.Database, in mspec.UpdateSpecIn) (bool, error) {
	if err := mongoconn.CheckConn(mongoMain); err != nil {
		return false, err
	}

	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	var setFields bson.D
	setFields = append(setFields, bson.E{"updated_at", time.Now()})

	if in.Name != nil {
		err := checkSpecExistsUpdate(ctx, mongoMain, &in)
		if err != nil {
			return false, err
		}

		setFields = append(setFields, bson.E{"name", in.UniqueName})
	}

	if in.Headers != nil {
		setFields = append(setFields, bson.E{"headers", *in.Headers})
	}

	didUpdateSpec := false
	if in.Spec != nil {
		setFields = append(setFields, bson.E{"spec", *in.Spec})

		isDiff, err := checkSpecChanged(ctx, mongoMain, in.TraceID, *in.Spec)
		if err != nil {
			return didUpdateSpec, err
		}
		didUpdateSpec = isDiff

		if isDiff {
			specStatus, err := mspec.GetSpecStatus(mspec.SPEC_STATUS_WAITING)
			if err != nil {
				return didUpdateSpec, err
			}

			// Change status because when spec is updated it will be sent to worker
			setFields = append(setFields, bson.E{"status", specStatus})
		}
	}

	_, err := c.UpdateOne(
		ctx,
		bson.D{{"trace_id", in.TraceID}},
		bson.D{
			{"$set", setFields},
		})
	if err != nil {
		return didUpdateSpec, errors.New(fmts.ConcatStr("unable to update existing spec by trace ID: ", in.TraceID, " - ", err.Error()))
	}
	return didUpdateSpec, nil
}

func checkSpecExistsUpdate(ctx context.Context, mongoMain *mongo.Database, in *mspec.UpdateSpecIn) (err error) {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	in.UniqueName = utils.SanitizeClientName(*in.Name)

	countName, err := c.CountDocuments(ctx, bson.D{
		{"name", in.UniqueName},
		bson.E{
			"trace_id", bson.M{"$ne": in.TraceID},
		},
	})
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to check if name already exists in other spec - ", err.Error()))
	}

	if countName > 0 {
		return errors.New("this name already exists in other spec")
	}
	return
}

func checkSpecChanged(ctx context.Context, mongoMain *mongo.Database, traceID, specNew string) (bool, error) {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	res := c.FindOne(ctx, bson.M{"trace_id": traceID})
	if err := res.Err(); err != nil {
		if err != mongo.ErrNoDocuments {
			return false, err
		}
		return false, errors.New(fmts.ConcatStr("unable to find spec with trace ID: ", traceID))
	}

	var sp mspec.GetSpecOnly
	if err := res.Decode(&sp); err != nil {
		if err != mongo.ErrNoDocuments {
			return false, err
		}
		return false, errors.New(fmts.ConcatStr("unable to decode spec with trace ID: ", traceID))
	}

	hashPrevious := crypt.HashSha256([]byte(sp.Spec))
	hashNew := crypt.HashSha256([]byte(specNew))
	if hashPrevious != hashNew {
		return true, nil
	}
	return false, nil
}
