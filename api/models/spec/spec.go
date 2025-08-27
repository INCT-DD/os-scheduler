package spec

import (
	"errors"
	"strings"
	"time"

	"github.com/jeffotoni/goscheduler/sdk/fmts"
)

var (
	SPEC_MONGO_DB_COLLECTION     = "spec"
	SPEC_DEL_MONGO_DB_COLLECTION = "spec_del"

	// The request has been created. It is waiting to be processed.
	SPEC_STATUS_WAITING = "WAITING"

	// The request is being processed.
	SPEC_STATUS_IN_PROGRESS = "IN_PROGRESS"

	// The spec yaml file has been generated
	SPEC_STATUS_READY_YAML = "READY_YAML"

	// The client code has been generated
	SPEC_STATUS_READY_CLIENT = "READY_CLIENT"

	// The spec has been tested and the process has been completed successfully.
	SPEC_STATUS_SUCCESS = "SUCCESS"

	// The request has been tested and there was one or more errors.
	SPEC_STATUS_ERROR = "ERROR"

	SPEC_STATUS_STEP_API             = "Received in the API"
	SPEC_STATUS_STEP_WORKER          = "Received in the worker"
	SPEC_STATUS_STEP_QUERY_YAML      = "Spec YAML file generated"
	SPEC_STATUS_STEP_CLIENT          = "Client code generated (not reviewed)"
	SPEC_STATUS_STEP_CLIENT_REVIEWED = "Client code generated and reviewed"
)

var specStatusMap map[string]SpecStatus = map[string]SpecStatus{
	SPEC_STATUS_WAITING: {
		Status:  SPEC_STATUS_WAITING,
		Message: "The spec has been created and it is now waiting to be processed.",
		Step:    []string{SPEC_STATUS_STEP_API},
	},
	SPEC_STATUS_IN_PROGRESS: {
		Status:  SPEC_STATUS_IN_PROGRESS,
		Message: "The spec is being processed.",
		Step:    []string{SPEC_STATUS_STEP_API, SPEC_STATUS_STEP_WORKER},
	},
	SPEC_STATUS_READY_YAML: {
		Status:  SPEC_STATUS_READY_YAML,
		Message: "The spec yaml configuration file has been generated.",
		Step:    []string{SPEC_STATUS_STEP_API, SPEC_STATUS_STEP_WORKER, SPEC_STATUS_STEP_QUERY_YAML},
	},
	SPEC_STATUS_READY_CLIENT: {
		Status:  SPEC_STATUS_READY_CLIENT,
		Message: "The client code has been generated.",
		Step:    []string{SPEC_STATUS_STEP_API, SPEC_STATUS_STEP_WORKER, SPEC_STATUS_STEP_QUERY_YAML, SPEC_STATUS_STEP_CLIENT},
	},
	SPEC_STATUS_SUCCESS: {
		Status:  SPEC_STATUS_SUCCESS,
		Message: "The spec has been completed successfully.",
		Step:    []string{SPEC_STATUS_STEP_API, SPEC_STATUS_STEP_WORKER, SPEC_STATUS_STEP_QUERY_YAML, SPEC_STATUS_STEP_CLIENT, SPEC_STATUS_STEP_CLIENT_REVIEWED},
	},
	SPEC_STATUS_ERROR: {
		Status:  SPEC_STATUS_ERROR,
		Message: "The spec has one or more errors.",
		Step:    []string{SPEC_STATUS_STEP_API, SPEC_STATUS_STEP_WORKER, SPEC_STATUS_STEP_QUERY_YAML},
	},
}

func GetSpecStatus(status string) (v SpecStatus, err error) {
	v, ok := specStatusMap[status]
	if !ok {
		err = errors.New(fmts.ConcatStr("Invalid status for spec: ", status))
		return
	}
	return
}

type CreateSpecReq struct {
	Name    *string            `json:"name"`
	Headers *map[string]string `json:"headers"`
	Spec    *string            `json:"spec"`
}

func (v *CreateSpecReq) Validate() error {
	if v.Name == nil {
		return errors.New("field 'name' is required")
	} else if len(strings.Trim(*v.Name, " ")) == 0 {
		return errors.New("field 'name' must not be empty")
	}

	if v.Spec == nil {
		return errors.New("field 'spec' is required")
	} else if len(*v.Spec) == 0 {
		return errors.New("field 'spec' must not be empty")
	}
	return nil
}

type CreateSpecIn struct {
	TraceID    string
	Name       string
	UniqueName string
	Spec       string
	Headers    *map[string]string
}

type CreateSpecOut struct {
	TraceID string `json:"trace_id"`
}

type UpdateSpecReq CreateSpecReq

func (v *UpdateSpecReq) Validate() error {
	if v.Name != nil {
		if len(strings.Trim(*v.Name, " ")) == 0 {
			return errors.New("field 'name' must not be empty")
		}
	}

	if v.Spec != nil {
		if len(*v.Spec) == 0 {
			return errors.New("field 'spec' must not be empty")
		}
	}
	return nil
}

type UpdateSpecIn struct {
	TraceID    string
	UniqueName string
	Name       *string
	Spec       *string
	Headers    *map[string]string
}

type DeleteSpecIn struct {
	TraceID string
}

type SpecDB struct {
	UUID      string            `json:"uuid" bson:"_id"`
	TraceID   string            `json:"trace_id" bson:"trace_id"`
	CreatedAt time.Time         `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time         `json:"updated_at,omitempty" bson:"updated_at,omitempty"`
	Name      string            `json:"name" bson:"name"`
	Status    SpecStatus        `json:"status" bson:"status"`
	Spec      string            `json:"spec" bson:"spec"`
	Headers   map[string]string `json:"headers" bson:"headers"`
	Client    ClientSpec        `json:"client" bson:"client"`
}

type ClientSpec struct {
	Endpoints map[string][]EndpointParams `json:"endpoints,omitempty" bson:"endpoints,omitempty"`
	Headers   []string                    `json:"headers,omitempty" bson:"headers,omitempty"`
	Servers   []string                    `json:"servers,omitempty" bson:"servers,omitempty"`
	URL       string                      `json:"url,omitempty" bson:"url,omitempty"`
}

type EndpointParams struct {
	Default  interface{}   `json:"default" bson:"default"`
	Enum     []interface{} `json:"enum" bson:"enum"`
	Name     string        `json:"name" bson:"name"`
	In       string        `json:"in" bson:"in"`
	Type     string        `json:"type" bson:"type"`
	Required bool          `json:"required" bson:"required"`
}

type SpecDBDel struct {
	UUID      string    `json:"uuid" bson:"_id"`
	TraceID   string    `json:"trace_id" bson:"trace_id"`
	DeletedAt time.Time `json:"deleted_at,omitempty" bson:"deleted_at,omitempty"`
	Data      SpecDB    `json:"data" bson:"data"`
}

type ServiceDataYaml struct {
	TraceID   string `yaml:"trace_id"`
	Name      string `yaml:"name"`
	UpdatedAt string `yaml:"updated_at"`
}

type GetOneSpecIn struct {
	TraceID            string
	ShouldReturnSpec   bool
	ShouldReturnClient bool
}

// Public fields of struct SpecDB (removes UUID)
type GetOneSpecOut struct {
	TraceID   string            `json:"trace_id" bson:"trace_id"`
	CreatedAt time.Time         `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time         `json:"updated_at" bson:"updated_at"`
	Name      string            `json:"name" bson:"name"`
	Status    SpecStatus        `json:"status" bson:"status"`
	Client    *ClientSpec       `json:"client,omitempty" bson:"client,omitempty"`
	Spec      string            `json:"spec,omitempty" bson:"spec,omitempty"`
	Headers   map[string]string `json:"headers,omitempty" bson:"headers,omitempty"`
}

type GetAllSpecIn struct {
	Offset             int64
	Limit              int64
	ShouldReturnSpec   bool
	ShouldReturnClient bool
}

type GetAllSpecOut struct {
	Count   int64           `json:"count"`
	Results []GetOneSpecOut `json:"results"`
}

type GetSpecStatusIn struct {
	TraceID string
}

type SpecStatus struct {
	Status  string   `json:"status" bson:"status"`
	Message string   `json:"message" bson:"message"`
	Error   string   `json:"error,omitempty" bson:"error,omitempty"`
	Step    []string `json:"step" bson:"step"`
}

type QueueMsg struct {
	TraceID   string    `json:"trace_id"`
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
}

type QueueMsgSpecData struct {
	TraceID string `json:"trace_id"`
}

type GetSpecOnly struct {
	Spec string `json:"spec" bson:"spec"`
}
