package middleware

import (
	"context"

	"github.com/jeffotoni/quick"
	"github.com/jeffotoni/quick/glog"
	"github.com/jeffotoni/quick/rand"
)

// Generates a trace ID and set it to the response Header.
// Returns the trace ID generated, a context with the trace ID and the cancel function for context.
func GetTraceId(c *quick.Ctx, key string) (traceID string, ctx context.Context, cancel context.CancelFunc) {
	traceID = rand.TraceID()
	c.Set(key, traceID)

	ctx, cancel = glog.CreateCtx().
		Set(key, traceID).
		Build()
	return
}
