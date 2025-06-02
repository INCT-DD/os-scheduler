package spec

import (
	"context"
	"errors"
	"time"

	mspec "github.com/jeffotoni/INCT-DD/os-scheduler/api/models/spec"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/crypt"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/fmts"
	mongoconn "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/mongo/conn"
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

	if in.Password != nil {
		passwordCrypt, err := crypt.Encrypt(*in.Password)
		if err != nil {
			return errors.New(fmts.ConcatStr("unable to update password crypt - ", err.Error()))
		}
		passwordCrypt = crypt.Encode64String(passwordCrypt)

		setFields = append(setFields, bson.E{"password", passwordCrypt})
	}

	if in.Username != nil {
		setFields = append(setFields, bson.E{"username", *in.Username})
	}

	if in.Token != nil {
		setFields = append(setFields, bson.E{"token", *in.Token})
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
