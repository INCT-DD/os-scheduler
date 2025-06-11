package main

import (
	"embed"

	apiconfig "github.com/jeffotoni/goscheduler/apidoc/config"
	"github.com/jeffotoni/goscheduler/sdk/config"
	"github.com/jeffotoni/quick"
)

//go:embed web/*
var staticFiles embed.FS

func main() {
	q := quick.New(quick.Config{
		NoBanner: !config.GLOGS_WRITE_STDOUT,
	})

	q.Get("/v1/apidoc/ping", func(c *quick.Ctx) error {
		c.Set("Content-Type", "application/json")
		return c.Status(quick.StatusOK).JSON(quick.M{
			"pong": "🏓 apidoc",
		})
	})

	q.Static("/web", staticFiles)

	q.Get("/v1/apidoc/swagger/cd656", func(c *quick.Ctx) error {
		c.File("./web/index.html")
		return nil
	})

	q.Listen(apiconfig.HTTP_PORT)
}
