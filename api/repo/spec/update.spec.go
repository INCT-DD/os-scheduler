package spec

import (
	"context"
	"errors"
	"time"

	mspec "github.com/jeffotoni/goscheduler/api/models/spec"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	mongoconn "github.com/jeffotoni/goscheduler/sdk/mongo/conn"
	"github.com/jeffotoni/goscheduler/sdk/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func UpdateSpec(ctx context.Context, mongoMain *mongo.Database, in mspec.UpdateSpecIn) error {
	if err := mongoconn.CheckConn(mongoMain); err != nil {
		return err
	}

	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	var setFields bson.D
	setFields = append(setFields, bson.E{"updated_at", time.Now()})

	if in.Name != nil {
		err := checkSpecExistsUpdate(ctx, mongoMain, &in)
		if err != nil {
			return err
		}

		setFields = append(setFields, bson.E{"name", in.UniqueName})
	}

	if in.Headers != nil {
		setFields = append(setFields, bson.E{"headers", *in.Headers})
	}

	if in.Spec != nil {
		setFields = append(setFields, bson.E{"spec", *in.Spec})

		specStatus, err := mspec.GetSpecStatus(mspec.SPEC_STATUS_WAITING)
		if err != nil {
			return err
		}

		// Change status because when spec is updated it will be sent to worker
		setFields = append(setFields, bson.E{"status", specStatus})
	}

	_, err := c.UpdateOne(
		ctx,
		bson.D{{"trace_id", in.TraceID}},
		bson.D{
			{"$set", setFields},
		})
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to update existing spec by trace ID: ", in.TraceID, " - ", err.Error()))
	}
	return nil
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
