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
	"go.mongodb.org/mongo-driver/mongo/options"
)

func ListSpec(ctx context.Context, mongoMain *mongo.Database, rd *redis.RedisConn, in mspec.GetAllSpecIn) (out *mspec.GetAllSpecOut, err error) {
	if err := mongoconn.CheckConn(mongoMain); err != nil {
		return nil, err
	}

	if err := rd.CheckConn(); err != nil {
		return nil, err
	}

	redisKey := fmts.Concat("spec_get_all_", in.Offset, "_", in.Limit)
	if resJson, err := rd.Get(redisKey); err == nil {

		if len(resJson) > 0 {
			err = json.Unmarshal([]byte(resJson), &out)
			if err != nil {
				return nil, err
			}
		}
	} else {
		c := mongoMain.Collection(mspec.SPEC_MONGO_DB_COLLECTION)

		count, err := c.CountDocuments(ctx, bson.D{})
		if err != nil {
			return nil, errors.New(fmts.ConcatStr("unable to get total count of specs - ", err.Error()))
		}

		opts := options.Find().
			SetLimit(in.Limit).
			SetSkip(in.Offset).
			SetSort(bson.D{
				{"updated_at", -1},
			})

		res, err := c.Find(
			ctx,
			bson.D{},
			opts,
		)
		if err != nil {
			if err != mongo.ErrNoDocuments {
				return nil, errors.New(fmts.ConcatStr("unable to find specs - ", err.Error()))
			}
			return nil, err
		}

		var specs []mspec.GetOneSpecOut
		if err = res.All(ctx, &specs); err != nil {
			if err != mongo.ErrNoDocuments {
				return nil, errors.New(fmts.ConcatStr("unable to list all specs - ", err.Error()))
			}
			return nil, err
		}

		out = &mspec.GetAllSpecOut{
			Count:   count,
			Results: specs,
		}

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
