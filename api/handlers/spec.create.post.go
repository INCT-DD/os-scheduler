package handlers

import (
	mspec "github.com/jeffotoni/INCT-DD/os-scheduler/api/models/spec"
	rspec "github.com/jeffotoni/INCT-DD/os-scheduler/api/repo/spec"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/config"
	mErrors "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/errors"
	z "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/glogs"
	mw "github.com/jeffotoni/INCT-DD/os-scheduler/sdk/middleware"
	"github.com/jeffotoni/quick"
)

func (s *HConn) SpecCreate(c *quick.Ctx) error {
	c.Set("Content-Type", "application/json")

	handler := "func (s *connects.HConn) SpecCreate(c *quick.Ctx)"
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

	if len(string(c.Body())) <= 0 {
		errMsg = "Empty body"

		z.Error(zl, z.LogData{Msg: errMsg, Code: quick.StatusBadRequest})
		return c.Status(quick.StatusBadRequest).JSON(mErrors.Errors{
			Error: errMsg,
			Code:  mErrors.REQUEST_BODY_EMPTY,
		})
	}

	var reqBody mspec.CreateSpecReq
	if err := c.BodyParser(&reqBody); err != nil {
		z.Error(zl, z.LogData{Msg: err.Error(), Code: quick.StatusBadRequest})
		return c.Status(quick.StatusBadRequest).JSON(mErrors.Errors{
			Error: err.Error(),
			Code:  mErrors.REQUEST_BODY_INVALID,
		})
	}

	if err := reqBody.Validate(); err != nil {
		z.Error(zl, z.LogData{Msg: err.Error(), Code: quick.StatusBadRequest})
		return c.Status(quick.StatusBadRequest).JSON(mErrors.Errors{
			Error: err.Error(),
			Code:  mErrors.REQUEST_BODY_INVALID,
		})
	}

	out, err := rspec.CreateSpec(ctx, mDB, mspec.CreateSpecIn{
		TraceID:  traceID,
		Username: *reqBody.Username,
		Password: *reqBody.Password,
		Token:    *reqBody.Token,
	})
	if err != nil {
		z.Error(zl, z.LogData{Msg: err.Error(), Code: quick.StatusBadRequest})
		return c.Status(quick.StatusBadRequest).JSON(mErrors.Errors{Error: err.Error()})
	}

	return c.Status(quick.StatusCreated).JSON(out)
}
