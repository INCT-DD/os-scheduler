package handlers

import (
	"strconv"

	mspec "github.com/jeffotoni/INCT-DD/os-scheduler/api/models/spec"
	rspec "github.com/jeffotoni/INCT-DD/os-scheduler/api/repo/spec"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/config"
	mErrors "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/errors"
	z "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/glogs"
	mw "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/middleware"
	"github.com/jeffotoni/quick"
)

func (s *HConn) SpecGetAll(c *quick.Ctx) error {
	c.Set("Content-Type", "application/json")

	handler := "func (s *connects.HConn) SpecGetAll(c *quick.Ctx)"
	service := "api.goscheduler"

	traceID, ctx, cancel := mw.GetTraceId(c, config.API_HEADER_TRACE_ID_KEY)
	defer cancel()

	var errMsg string

	zl := z.New(handler, service, traceID, c)

	mDB, err := s.MongoCg.GetDatabase(config.MAIN_MONGO_DB_NAME)
	if err != nil {
		errMsg = "This action is not possible at this time due to a server issue. Wait a brief moment and try again."

		z.Error(zl, z.LogData{Msg: err.Error(), Code: quick.StatusInternalServerError})
		return c.Status(quick.StatusInternalServerError).JSON(mErrors.Errors{
			Error: errMsg,
			Code:  mErrors.INTERNAL_SERVER_ERROR,
		})
	}

	offset := 0
	offsetStr := c.Param("offset")
	if len(offsetStr) > 0 {
		offset, err = strconv.Atoi(offsetStr)
		if err != nil {
			z.Error(zl, z.LogData{Msg: err.Error(), Code: quick.StatusBadRequest})
			return c.Status(quick.StatusBadRequest).JSON(mErrors.Errors{
				Error: err.Error(),
				Code:  mErrors.REQUIRED_URL_PARAM_MISSING,
			})
		}
	}
	if offset < 0 {
		offset = 0
	}

	limit := 100
	limitStr := c.Param("limit")
	if len(limitStr) > 0 {
		limit, err = strconv.Atoi(limitStr)
		if err != nil {
			z.Error(zl, z.LogData{Msg: err.Error(), Code: quick.StatusBadRequest})
			return c.Status(quick.StatusBadRequest).JSON(mErrors.Errors{
				Error: err.Error(),
				Code:  mErrors.REQUIRED_URL_PARAM_MISSING,
			})
		}
	}

	if limit > 100 || limit < 1 {
		limit = 100
	}

	out, err := rspec.ListSpec(ctx, mDB, s.Redis, mspec.GetAllSpecIn{
		Offset: int64(offset),
		Limit:  int64(limit),
	})
	if err != nil {
		z.Error(zl, z.LogData{Msg: err.Error(), Code: quick.StatusBadRequest})
		return c.Status(quick.StatusBadRequest).JSON(mErrors.Errors{Error: err.Error()})
	}

	return c.Status(quick.StatusOK).JSON(out)
}
