package main

import (
	"embed"

	apiconfig "github.com/jeffotoni/INCT-DD/os-scheduler/apidoc/config"
	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/config"
	"github.com/jeffotoni/quick"
)

//go:embed web/*
var staticFiles embed.FS

func main() {
	q := quick.New(quick.Config{
		NoBanner: !config.GLOGS_WRITE_STDOUT,
	})

	q.Get("/v1/apidoc/ping", func(c *quick.Ctx) error {
		return c.Status(200).JSON(quick.M{
			"pong": "apidoc",
		})
	})

	q.Static("/web", staticFiles)

	q.Get("/v1/apidoc/swagger/cd656", func(c *quick.Ctx) error {
		c.File("./web/index.html")
		return nil
	})

	q.Listen(apiconfig.HTTP_PORT)
}
