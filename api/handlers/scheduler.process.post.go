package handlers

import (
	mscheduler "github.com/jeffotoni/goscheduler/api/models/scheduler"
	rscheduler "github.com/jeffotoni/goscheduler/api/repo/scheduler"
	"github.com/jeffotoni/goscheduler/sdk/config"
	mErrors "github.com/jeffotoni/goscheduler/sdk/errors"
	z "github.com/jeffotoni/goscheduler/sdk/glogs"
	mw "github.com/jeffotoni/goscheduler/sdk/middleware"
	"github.com/jeffotoni/quick"
)

func (s *HConn) SchedulerProcessPost(c *quick.Ctx) error {
	c.Set("Content-Type", "application/json")

	handler := "func (s *connects.HConn) SchedulerProcessPost(c *quick.Ctx)"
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

	var reqBody mscheduler.SchedulerProcessReq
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

	sp, err := rscheduler.SaveProcess(ctx, zl, mDB, reqBody)
	if err != nil {
		z.Error(zl, z.LogData{Msg: err.Error(), Code: quick.StatusBadRequest})
		return c.Status(quick.StatusBadRequest).JSON(mErrors.Errors{
			Error: err.Error(),
			Code:  mErrors.INTERNAL_SERVER_ERROR,
		})
	}

	go rscheduler.PublishProcess(ctx, zl, s.RabbitMQP, sp)

	ok := map[string]string{
		"trace_id": sp.TraceID,
		"status":   sp.Status.Status,
		"msg":      "Your request is waiting to be processed.",
	}
	return c.Status(quick.StatusOK).JSON(ok)
}
