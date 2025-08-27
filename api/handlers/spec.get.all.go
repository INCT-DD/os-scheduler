package handlers

import (
	"strconv"

	mspec "github.com/jeffotoni/goscheduler/api/models/spec"
	rspec "github.com/jeffotoni/goscheduler/api/repo/spec"
	"github.com/jeffotoni/goscheduler/sdk/config"
	mErrors "github.com/jeffotoni/goscheduler/sdk/errors"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	z "github.com/jeffotoni/goscheduler/sdk/glogs"
	mw "github.com/jeffotoni/goscheduler/sdk/middleware"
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

	specParam := c.QueryParam("spec")
	shouldReturnSpec := false
	if len(specParam) > 0 {
		shouldReturnSpec, err = strconv.ParseBool(specParam)
		if err != nil {
			errMsg = "query param 'spec' is not valid"

			z.Error(zl, z.LogData{Msg: fmts.ConcatStr(errMsg, " - ", err.Error()), Code: quick.StatusBadRequest})
			return c.Status(quick.StatusBadRequest).JSON(mErrors.Errors{Error: errMsg})
		}
	}

	clientParam := c.QueryParam("client")
	shouldReturnClient := false
	if len(clientParam) > 0 {
		shouldReturnClient, err = strconv.ParseBool(clientParam)
		if err != nil {
			errMsg = "query param 'client' is not valid"

			z.Error(zl, z.LogData{Msg: fmts.ConcatStr(errMsg, " - ", err.Error()), Code: quick.StatusBadRequest})
			return c.Status(quick.StatusBadRequest).JSON(mErrors.Errors{Error: errMsg})
		}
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
		Offset:             int64(offset),
		Limit:              int64(limit),
		ShouldReturnSpec:   shouldReturnSpec,
		ShouldReturnClient: shouldReturnClient,
	})
	if err != nil {
		z.Error(zl, z.LogData{Msg: err.Error(), Code: quick.StatusBadRequest})
		return c.Status(quick.StatusBadRequest).JSON(mErrors.Errors{Error: err.Error()})
	}

	return c.Status(quick.StatusOK).JSON(out)
}
