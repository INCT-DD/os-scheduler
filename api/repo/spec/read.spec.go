package spec

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	mspec "github.com/jeffotoni/INCT-DD/os-scheduler/api/models/spec"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/fmts"
	mongoconn "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/mongo/conn"
	redis "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/redis/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func ReadSpec(ctx context.Context, mongoMain *mongo.Database, rd *redis.RedisConn, in mspec.GetOneSpecIn) (out *mspec.GetOneSpecOut, err error) {
	if err := mongoconn.CheckConn(mongoMain); err != nil {
		return nil, err
	}

	if err := rd.CheckConn(); err != nil {
		return nil, err
	}

	redisKey := fmts.Concat("spec_get_one_", in.TraceID)
	if resJson, err := rd.Get(redisKey); err == nil {

		if len(resJson) > 0 {
			err = json.Unmarshal([]byte(resJson), &out)
			if err != nil {
				return nil, err
			}
		}
	} else {
		c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

		res := c.FindOne(ctx, bson.M{"trace_id": in.TraceID})
		if err := res.Err(); err != nil {
			if err != mongo.ErrNoDocuments {
				return nil, errors.New(fmts.ConcatStr("there was an error finding spec - ", err.Error()))
			}
			return nil, errors.New(fmts.ConcatStr("unable to find spec with trace ID: ", in.TraceID))
		}

		var sp mspec.GetOneSpecOut
		if err := res.Decode(&sp); err != nil {
			if err != mongo.ErrNoDocuments {
				return nil, errors.New(fmts.ConcatStr("there was an error decoding spec - ", err.Error()))
			}
			return nil, errors.New(fmts.ConcatStr("unable to decode spec with trace ID: ", in.TraceID))
		}

		out = &sp

		bRes, err := json.Marshal(&out)
		if err != nil {
			return nil, err
		}

		err = rd.Set(redisKey, string(bRes), time.Duration(time.Minute*2))
		if err != nil {
			if !errors.Is(err, context.DeadlineExceeded) {
				return nil, err
			}
		}
	}
	return out, nil
}
