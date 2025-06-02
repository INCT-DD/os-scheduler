package scheduler

import (
	"errors"
	"time"

	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/fmts"
)

var (
	SCHEDULER_PROCESS_MONGO_DB_COLLECTION = "scheduler_process"

	// The request has been created. It is waiting to be processed.
	SCHEDULER_PROCESS_STATUS_WAITING = "WAITING"

	// The request is being processed.
	SCHEDULER_PROCESS_STATUS_IN_PROGRESS = "IN_PROGRESS"

	// The request has been processed and is now ready to be tested.
	SCHEDULER_PROCESS_STATUS_READY = "READY"

	// The request has been tested and the process has been completed successfully.
	SCHEDULER_PROCESS_STATUS_SUCCESS = "SUCCESS"

	// The request has been tested and there was one or more errors.
	SCHEDULER_PROCESS_STATUS_ERROR = "ERROR"
)

var schedulerProcessStatusMap map[string]SchedulerProcessStatus = map[string]SchedulerProcessStatus{
	SCHEDULER_PROCESS_STATUS_WAITING: {
		Status:      SCHEDULER_PROCESS_STATUS_WAITING,
		Description: "The request has been created. It is waiting to be processed.",
	},
	SCHEDULER_PROCESS_STATUS_IN_PROGRESS: {
		Status:      SCHEDULER_PROCESS_STATUS_IN_PROGRESS,
		Description: "The request is being processed.",
	},
	SCHEDULER_PROCESS_STATUS_READY: {
		Status:      SCHEDULER_PROCESS_STATUS_READY,
		Description: "The request has been processed and is now ready to be tested.",
	},
	SCHEDULER_PROCESS_STATUS_SUCCESS: {
		Status:      SCHEDULER_PROCESS_STATUS_SUCCESS,
		Description: "The request has been tested and the process has been completed successfully.",
	},
	SCHEDULER_PROCESS_STATUS_ERROR: {
		Status:      SCHEDULER_PROCESS_STATUS_ERROR,
		Description: "The request has been tested and there was one or more errors.",
	},
}

func GetProcessStatus(status string) (v SchedulerProcessStatus, err error) {
	v, ok := schedulerProcessStatusMap[status]
	if !ok {
		err = errors.New(fmts.ConcatStr("Invalid status for scheduler process: ", status))
		return
	}
	return
}

type SchedulerProcess struct {
	TraceID   string             `json:"trace_id"`
	Timestamp time.Time          `json:"timestamp"`
	Data      SchedulerProcessDB `json:"data"`
}

type SchedulerProcessDB struct {
	UUID      string                 `json:"uuid" bson:"_id"`
	TraceID   string                 `json:"trace_id" bson:"trace_id"`
	Timestamp time.Time              `json:"timestamp" bson:"timestamp"`
	Status    string                 `json:"status" bson:"status"`
	Data      map[string]interface{} `json:"data" bson:"data"`
}

type SchedulerProcessGetOneIn struct {
	TraceID string
}

type SchedulerProcessStatus struct {
	Status      string `json:"status"`
	Description string `json:"description"`
}
