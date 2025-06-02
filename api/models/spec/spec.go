package spec

import (
	"errors"
	"time"
)

var (
	SPEC_MONGO_DB_COLLECTION     = "spec"
	SPEC_DEL_MONGO_DB_COLLECTION = "spec_del"
)

type CreateSpecReq struct {
	Username *string `json:"username"`
	Password *string `json:"password"`
	Token    *string `json:"token"`
}

func (v *CreateSpecReq) Validate() error {
	if v.Username == nil {
		return errors.New("field 'username' is required")
	}

	if len(*v.Username) == 0 {
		return errors.New("field 'username' must not be empty")
	}

	if v.Password == nil {
		return errors.New("field 'password' is required")
	}

	if len(*v.Password) == 0 {
		return errors.New("field 'password' must not be empty")
	}

	if v.Token == nil {
		return errors.New("field 'token' is required")
	}

	if len(*v.Token) == 0 {
		return errors.New("field 'token' must not be empty")
	}
	return nil
}

type CreateSpecIn struct {
	TraceID  string
	Username string
	Password string
	Token    string
}

type CreateSpecOut struct {
	TraceID string `json:"trace_id"`
}

type UpdateSpecReq CreateSpecReq

func (v *UpdateSpecReq) Validate() error {
	if v.Username != nil {
		if len(*v.Username) == 0 {
			return errors.New("field 'username' must not be empty")
		}
	}

	if v.Password != nil {
		if len(*v.Password) == 0 {
			return errors.New("field 'password' must not be empty")
		}
	}

	if v.Token != nil {
		if len(*v.Token) == 0 {
			return errors.New("field 'token' must not be empty")
		}
	}
	return nil
}

type UpdateSpecIn struct {
	TraceID  string
	Username *string
	Password *string
	Token    *string
}

type DeleteSpecIn struct {
	TraceID string
}

type SpecDB struct {
	UUID      string    `json:"uuid" bson:"_id"`
	TraceID   string    `json:"trace_id" bson:"trace_id"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at,omitempty" bson:"updated_at,omitempty"`
	Username  string    `json:"username" bson:"username"`
	Password  string    `json:"password" bson:"password"`
	Token     string    `json:"token" bson:"token"`
}

type SpecDBDel struct {
	UUID      string    `json:"uuid" bson:"_id"`
	TraceID   string    `json:"trace_id" bson:"trace_id"`
	DeletedAt time.Time `json:"deleted_at,omitempty" bson:"deleted_at,omitempty"`
	Data      SpecDB    `json:"data" bson:"data"`
}

type GetOneSpecIn struct {
	TraceID string
}

// Public fields of struct SpecDB (removes UUID, password)
type GetOneSpecOut struct {
	TraceID   string    `json:"trace_id" bson:"trace_id"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
	Username  string    `json:"username" bson:"username"`
	Token     string    `json:"token" bson:"token"`
}

type GetAllSpecIn struct {
	Offset int64
	Limit  int64
}

type GetAllSpecOut struct {
	Count   int64           `json:"count"`
	Results []GetOneSpecOut `json:"results"`
}
