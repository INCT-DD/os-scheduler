package models

import "time"

var (
	QUEUE_MSG_TYPE_SCHEDULER_PROCESS          = "SCHEDULER_PROCESS"
	QUEUE_MSG_TYPE_SCHEDULER_PROCESS_RESPONSE = "SCHEDULER_PROCESS_RESPONSE"
	QUEUE_MSG_TYPE_SPEC                       = "SPEC"
	QUEUE_MSG_TYPE_SPEC_UPDATE                = "SPEC_UPDATE"
	QUEUE_MSG_TYPE_SPEC_CLIENT_GENERATED      = "SPEC_CLIENT_GENERATED"
)

type QueueMsg struct {
	TraceID   string      `json:"trace_id"`
	Type      string      `json:"type"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data"`
}
