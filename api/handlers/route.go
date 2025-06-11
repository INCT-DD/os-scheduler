package handlers

import (
	"time"

	"github.com/jeffotoni/goscheduler/sdk/config"
	connects "github.com/jeffotoni/goscheduler/sdk/connects"
	"github.com/jeffotoni/quick"
	"github.com/jeffotoni/quick/middleware/basicauth"
	"github.com/jeffotoni/quick/middleware/compress"
	"github.com/jeffotoni/quick/middleware/cors"
	"github.com/jeffotoni/quick/middleware/limiter"
	"github.com/jeffotoni/quick/middleware/logger"
)

func AllRoutes(q *quick.Quick, hconn *connects.HConn) {
	// define HConn
	h := &HConn{HConn: hconn}

	q.Get("/v1/api/ping", h.Ping)

	q.Use(cors.New())
	q.Use(logger.New())
	q.Use(compress.Gzip())
	q.Use(basicauth.BasicAuth(config.API_SCHEDULER_AUTH_USERNAME, config.API_SCHEDULER_AUTH_PASSWORD))

	// group scheduler
	gsche := q.Group("/v1/api/scheduler")
	gsche.Use(limiter.New(limiter.Config{
		Max:        100,
		Expiration: 1 * time.Second,
		KeyGenerator: func(c *quick.Ctx) string {
			return c.RemoteIP()
		},
		LimitReached: func(c *quick.Ctx) error {
			c.Set("Content-Type", "application/json")
			return c.Status(quick.StatusTooManyRequests).SendString(`{"msg":"Much Request #bloqued"}`)
		},
	}))

	gsche.Post("/process", h.SchedulerProcessPost)
	gsche.Get("/process/:id", h.SchedulerProcessGet)
	gsche.Get("/process/:id/status", h.SchedulerProcessStatusGet)
	gsche.Get("/process/:id/response", h.SchedulerProcessResponseGet)

	//////// group spec
	gspec := q.Group("/v1/api/spec")
	gspec.Use(limiter.New(limiter.Config{
		Max:        100,
		Expiration: 3 * time.Second,
		KeyGenerator: func(c *quick.Ctx) string {
			return c.RemoteIP()
		},
		LimitReached: func(c *quick.Ctx) error {
			c.Set("Content-Type", "application/json")
			return c.Status(quick.StatusTooManyRequests).SendString(`{"msg":"Much Request #bloqued"}`)
		},
	}))

	gspec.Post("/", h.SpecCreate)
	gspec.Get("/:id", h.SpecGetOne)
	gspec.Get("/:id/status", h.SpecStatusGet)
	gspec.Put("/:id", h.SpecUpdate)
	gspec.Delete("/:id", h.SpecDelete)
	gspec.Get("/:offset/:limit", h.SpecGetAll)
}
