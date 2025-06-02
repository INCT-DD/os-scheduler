package handlers

import (
	"github.com/jeffotoni/quick"
)

// Ping pong
func (s *HConn) Ping(c *quick.Ctx) error {
	c.Set("Content-Type", "application/json")
	return c.Status(quick.StatusOK).SendString(`{"pong":"🏓 scheduler"}`)
}
