package spec

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	mspec "github.com/jeffotoni/goscheduler/api/models/spec"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	mongoconn "github.com/jeffotoni/goscheduler/sdk/mongo/conn"
	"github.com/jeffotoni/goscheduler/sdk/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreateSpec(ctx context.Context, mongoMain *mongo.Database, in mspec.CreateSpecIn) (*mspec.CreateSpecOut, error) {
	if err := mongoconn.CheckConn(mongoMain); err != nil {
		return nil, err
	}

	err := checkSpecExistsCreate(ctx, mongoMain, &in)
	if err != nil {
		return nil, err
	}

	err = createSpec(ctx, mongoMain, &in)
	if err != nil {
		return nil, err
	}

	return &mspec.CreateSpecOut{
		TraceID: in.TraceID,
	}, nil
}

func checkSpecExistsCreate(ctx context.Context, mongoMain *mongo.Database, in *mspec.CreateSpecIn) (err error) {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	in.UniqueName = utils.SanitizeClientName(in.Name)

	countTraceID, err := c.CountDocuments(ctx, bson.D{
		{"trace_id", in.TraceID},
	})
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to check if trace ID already exists - ", err.Error()))
	}

	if countTraceID > 0 {
		return errors.New("trace ID already exists")
	}

	countName, err := c.CountDocuments(ctx, bson.D{
		{"name", in.UniqueName},
	})
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to check if name already exists - ", err.Error()))
	}

	if countName > 0 {
		return errors.New("name already exists")
	}
	return
}

func createSpec(ctx context.Context, mongoMain *mongo.Database, in *mspec.CreateSpecIn) (err error) {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	objUUID := uuid.NewString()

	specStatus, err := mspec.GetSpecStatus(mspec.SPEC_STATUS_WAITING)
	if err != nil {
		return err
	}

	objDB := mspec.SpecDB{
		UUID:      objUUID,
		TraceID:   in.TraceID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      in.UniqueName,
		Spec:      in.Spec,
		Status:    specStatus,
	}

	if in.Headers != nil {
		objDB.Headers = *in.Headers
	}

	_, err = c.InsertOne(ctx, objDB)
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to create spec - ", err.Error()))
	}
	return nil
}
