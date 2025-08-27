package scheduler

import (
	"errors"
	"strings"
	"time"

	"github.com/jeffotoni/goscheduler/sdk/fmts"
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

	SCHEDULER_PROCESS_STATUS_STEP_API          = "Received in the API"
	SCHEDULER_PROCESS_STATUS_STEP_WORKER       = "Received in the worker"
	SCHEDULER_PROCESS_STATUS_STEP_EXEC_COMMAND = "Executed command successfully"
)

var schedulerProcessStatusMap map[string]SchedulerProcessStatus = map[string]SchedulerProcessStatus{
	SCHEDULER_PROCESS_STATUS_WAITING: {
		Status:  SCHEDULER_PROCESS_STATUS_WAITING,
		Message: "The request has been created. It is waiting to be processed.",
		Step:    []string{SCHEDULER_PROCESS_STATUS_STEP_API},
	},
	SCHEDULER_PROCESS_STATUS_IN_PROGRESS: {
		Status:  SCHEDULER_PROCESS_STATUS_IN_PROGRESS,
		Message: "The request is being processed.",
		Step:    []string{SCHEDULER_PROCESS_STATUS_STEP_API, SCHEDULER_PROCESS_STATUS_STEP_WORKER},
	},
	SCHEDULER_PROCESS_STATUS_SUCCESS: {
		Status:  SCHEDULER_PROCESS_STATUS_SUCCESS,
		Message: "The request has been executed and the process has been completed successfully.",
		Step:    []string{SCHEDULER_PROCESS_STATUS_STEP_API, SCHEDULER_PROCESS_STATUS_STEP_WORKER, SCHEDULER_PROCESS_STATUS_STEP_EXEC_COMMAND},
	},
	SCHEDULER_PROCESS_STATUS_ERROR: {
		Status:  SCHEDULER_PROCESS_STATUS_ERROR,
		Message: "There was one or more errors trying to execute scheduler process.",
		Step:    []string{SCHEDULER_PROCESS_STATUS_STEP_API, SCHEDULER_PROCESS_STATUS_STEP_WORKER},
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

type SchedulerProcessReq struct {
	Service     *string                 `json:"service"`
	Method      *string                 `json:"method"`
	Endpoint    *string                 `json:"endpoint"`
	Headers     *map[string]string      `json:"headers" bson:"headers"`
	QueryParams *map[string]interface{} `json:"query_params"`
	UrlParams   *map[string]interface{} `json:"url_params"`
	ReqBody     *interface{}            `json:"req_body"`
}

func (v *SchedulerProcessReq) Validate() error {
	if v.Service == nil {
		return errors.New("field 'service' is required")
	} else if len(strings.Trim(*v.Service, " ")) == 0 {
		return errors.New("field 'service' must not be empty")
	}

	if v.Method == nil {
		return errors.New("field 'method' is required")
	} else if len(strings.Trim(*v.Method, " ")) == 0 {
		return errors.New("field 'method' must not be empty")
	}

	if v.Endpoint == nil {
		return errors.New("field 'endpoint' is required")
	} else if len(strings.Trim(*v.Endpoint, " ")) == 0 {
		return errors.New("field 'endpoint' must not be empty")
	}
	return nil
}

type SchedulerProcess struct {
	TraceID   string    `json:"trace_id"`
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
}

type SchedulerProcessDB struct {
	UUID          string                 `json:"uuid" bson:"_id"`
	TraceID       string                 `json:"trace_id" bson:"trace_id"`
	Timestamp     time.Time              `json:"timestamp" bson:"timestamp"`
	Status        SchedulerProcessStatus `json:"status" bson:"status"`
	Service       string                 `json:"service" bson:"service"`
	Method        string                 `json:"method" bson:"method"`
	Endpoint      string                 `json:"endpoint" bson:"endpoint"`
	Headers       map[string]string      `json:"headers" bson:"headers"`
	HeadersMerged *map[string]string     `json:"headers_merged,omitempty" bson:"headers_merged,omitempty"`
	QueryParams   map[string]interface{} `json:"query_params" bson:"query_params"`
	UrlParams     map[string]interface{} `json:"url_params" bson:"url_params"`
	ReqBody       interface{}            `json:"req_body" bson:"req_body"`
	Response      string                 `json:"response" bson:"response"`
}

// Public fields of struct SchedulerProcessDB (removes UUID, response)
type SchedulerProcessGetOneOut struct {
	TraceID     string                 `json:"trace_id" bson:"trace_id"`
	Timestamp   time.Time              `json:"timestamp" bson:"timestamp"`
	Status      SchedulerProcessStatus `json:"status" bson:"status"`
	Service     string                 `json:"service" bson:"service"`
	Method      string                 `json:"method" bson:"method"`
	Endpoint    string                 `json:"endpoint" bson:"endpoint"`
	Headers     map[string]string      `json:"headers" bson:"headers"`
	QueryParams map[string]interface{} `json:"query_params" bson:"query_params"`
	UrlParams   map[string]interface{} `json:"url_params" bson:"url_params"`
	ReqBody     interface{}            `json:"req_body" bson:"req_body"`
}

type SchedulerProcessGetOneIn struct {
	TraceID string
}

type SchedulerProcessStatus struct {
	Status  string   `json:"status" bson:"status"`
	Message string   `json:"message" bson:"message"`
	Error   string   `json:"error,omitempty" bson:"error,omitempty"`
	Step    []string `json:"step" bson:"step"`
}
