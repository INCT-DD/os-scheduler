package spec

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	mspec "github.com/jeffotoni/INCT-DD/os-scheduler/api/models/spec"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/crypt"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/fmts"
	mongoconn "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/mongo/conn"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreateSpec(ctx context.Context, mongoMain *mongo.Database, in mspec.CreateSpecIn) (*mspec.CreateSpecOut, error) {
	if err := mongoconn.CheckConn(mongoMain); err != nil {
		return nil, err
	}

	exists, specData, err := checkSpecExists(ctx, mongoMain, in.TraceID)
	if err != nil {
		return nil, err
	}

	if !exists {
		err = createSpec(ctx, mongoMain, in)
		if err != nil {
			return nil, err
		}
	} else {
		err = updateSpec(ctx, mongoMain, in, specData)
		if err != nil {
			return nil, err
		}
	}

	return &mspec.CreateSpecOut{
		TraceID: in.TraceID,
	}, nil
}

func checkSpecExists(ctx context.Context, mongoMain *mongo.Database, traceID string) (exists bool, objCheck mspec.SpecDB, err error) {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	res := c.FindOne(
		ctx,
		bson.D{
			{"trace_id", traceID},
		},
	)
	err = res.Err()
	if err != nil {
		if err != mongo.ErrNoDocuments {
			return false, mspec.SpecDB{}, errors.New(fmts.ConcatStr("unable to check if spec already exists - ", err.Error()))
		}
	}

	err = res.Decode(&objCheck)
	if err != nil {
		if err != mongo.ErrNoDocuments {
			return false, mspec.SpecDB{}, errors.New(fmts.ConcatStr("unable to decode existing spec - ", err.Error()))
		}
	}

	if len(objCheck.UUID) > 0 {
		return true, objCheck, nil
	}
	return false, mspec.SpecDB{}, nil
}

func createSpec(ctx context.Context, mongoMain *mongo.Database, in mspec.CreateSpecIn) (err error) {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	objUUID := uuid.NewString()

	in.Password, err = crypt.Encrypt(in.Password)
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to crypt password - ", err.Error()))
	}
	in.Password = crypt.Encode64String(in.Password)

	objDB := mspec.SpecDB{
		UUID:      objUUID,
		TraceID:   in.TraceID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Username:  in.Username,
		Password:  in.Password,
		Token:     in.Token,
	}

	_, err = c.InsertOne(ctx, objDB)
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to create spec - ", err.Error()))
	}
	return nil
}

func updateSpec(ctx context.Context, mongoMain *mongo.Database, in mspec.CreateSpecIn, objCheck mspec.SpecDB) (err error) {
	c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

	in.Password, err = crypt.Encrypt(in.Password)
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to crypt password - ", err.Error()))
	}
	in.Password = crypt.Encode64String(in.Password)

	objDB := objCheck
	objDB.UpdatedAt = time.Now()
	objDB.Username = in.Username
	objDB.Password = in.Password
	objDB.Token = in.Token

	_, err = c.UpdateByID(
		ctx,
		objDB.UUID,
		bson.D{
			{"$set", objDB},
		})
	if err != nil {
		return errors.New(fmts.ConcatStr("unable to update existing spec - ", err.Error()))
	}
	return nil
}
