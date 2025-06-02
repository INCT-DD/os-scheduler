package glogs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/jeffotoni/quick"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type Log struct {
	QuickCtx     *quick.Ctx
	TraceID      string
	Handler      string
	Service      string
	UserCreate   string
	Code         int
	Condicao     string
	TimeStart    time.Time
	TimeEnd      time.Time
	Latency      string
	QueueMsgBody string
}

type Event struct {
	e *zerolog.Event
}

type LogData struct {
	Msg       string
	Code      int
	LogData   *LogDataModel
	OtherData interface{}
}

type LogDataModel struct {
	Id          string    `json:"id,omitempty" bson:"_id"`
	JobName     string    `json:"job-name,omitempty" bson:"job-name,omitempty"`
	JobSpec     string    `json:"job-spec,omitempty" bson:"job-spec,omitempty"`
	Type        string    `json:"type,omitempty" bson:"type,omitempty"`
	Timestamp   time.Time `json:"timestamp,omitempty" bson:"timestamp,omitempty"`
	Description string    `json:"description,omitempty" bson:"descriptions,omitempty"`
	Url         string    `json:"url,omitempty" bson:"url,omitempty"`
	Version     string    `json:"version,omitempty" bson:"version,omitempty"`
	Service     string    `json:"service,omitempty" bson:"service,omitempty"`
	Handler     string    `json:"handler,omitempty" bson:"handler,omitempty"`
	Status      int       `json:"status,omitempty" bson:"status,omitempty"`
	RespBody    any       `json:"resp_body,omitempty" bson:"resp_body,omitempty"`
	Level       string    `json:"level,omitempty" bson:"level,omitempty"`
	Data        string    `json:"data,omitempty" bson:"data,omitempty"`
	Msgid       string    `json:"msgid,omitempty" bson:"msgid,omitempty"`
	Msg         string    `json:"msg,omitempty" bson:"msg,omitempty"`
	Method      string    `json:"method,omitempty" bson:"method,omitempty"`
}

type MultipartFormFile struct {
	FileName string `json:"file_name" bson:"file_name"`
	FileSize int64  `json:"file_size" bson:"file_size"`
	FileType string `json:"file_type" bson:"file_type"`
}

type MultipartForm struct {
	Files  map[string][]MultipartFormFile `json:"files" bson:"files"`
	Fields map[string]interface{}         `json:"fields" bson:"fields"`
}

func (e *Event) Str(key string, val string) *Event {
	e.e.Str(key, val)
	return e
}

func (e *Event) Int(key string, val int) *Event {
	e.e.Int(key, val)
	return e
}

func (e *Event) RawJSON(key string, b []byte) *Event {
	e.e.RawJSON(key, b)
	return e
}

func (e *Event) Send() {
	e.Msg("")
}

func (e *Event) Msg(msg string) {
	switch GLOGS_LOG_TYPE {
	case "null":
		break
	case "dev":
		e.e.Msg(msg)
	case "prod":
		//mongo insert
		break
	default:
		e.e.Msg(msg)
	}
}

func New(handler, service, traceID string, qCtx *quick.Ctx) Log {
	var log = Log{
		Handler:   handler,
		Service:   service,
		TraceID:   traceID,
		TimeStart: time.Now(),
	}

	if qCtx != nil {
		log.QuickCtx = qCtx
	}
	return log
}

func NewWorker(traceID string) Log {
	var log = Log{
		TraceID:   traceID,
		TimeStart: time.Now(),
	}
	return log
}

func Error(zl Log, logData LogData) {
	if GLOGS_WRITE_STDOUT {
		zl.HandleError(zl, logData)
	}

	if GLOGS_INSERT_MONGODB {
		wlog := bytes.NewBuffer([]byte{})
		Write("error", zl, wlog, logData)

		go Insert(zl, wlog)
	}
}

func (zl Log) HandleError(l Log, logData LogData) {
	switch GLOGS_LOG_TYPE {
	case "json":
		log.Logger = zerolog.New(os.Stdout)
	case "text":
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	default:
		log.Logger = zerolog.New(os.Stdout)
	}

	e := log.Error()
	SetFields(e, l, logData)

	e.Msg(logData.Msg)
}

func Debug(zl Log, logData LogData) {
	if GLOGS_WRITE_STDOUT {
		zl.HandleDebug(zl, logData)
	}

	if GLOGS_INSERT_MONGODB {
		wlog := bytes.NewBuffer([]byte{})
		Write("debug", zl, wlog, logData)

		go Insert(zl, wlog)
	}
	return
}

func (zl Log) HandleDebug(l Log, logData LogData) {
	switch GLOGS_LOG_TYPE {
	case "json":
		log.Logger = zerolog.New(os.Stdout)
		break
	case "text":
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
		break
	default:
		log.Logger = zerolog.New(os.Stdout)
	}

	e := log.Debug()
	SetFields(e, l, logData)

	e.Msg(logData.Msg)
}

func Insert(zlog Log, wlog *bytes.Buffer) {
	m, err := JsonToMap(wlog.Bytes())
	if err != nil {
		fmt.Println("could not convert log JSON to map - ", err.Error())
		return
	}

	err = InsertLog(
		context.Background(),
		m,
	)
	if err != nil {
		fmt.Println("could not insert log in database - ", err.Error())
		return
	}
}

func Write(logType string, zlog Log, w io.Writer, logData LogData) *Event {
	return zlog.WithWriter(logType, w, logData)
}

func (l Log) WithWriter(logType string, w io.Writer, logData LogData) *Event {
	log.Logger = zerolog.New(w)

	var e *zerolog.Event
	if logType == "debug" {
		e = log.Debug()
	} else {
		e = log.Error()
	}
	SetFields(e, l, logData)

	e.Msg(logData.Msg)
	return &Event{e: e}
}

func SetFields(e *zerolog.Event, l Log, logData LogData) {
	e = e.Str("@timestamp", time.Now().Format("2006-01-02T15:04:05.000Z")).
		Str("data", time.Now().Format("2006-01-02 15:04:05")).
		Str(GLOGS_TRACE_ID_KEY, l.TraceID).
		Str("service", l.Service).
		Str("handler", l.Handler).
		Str("time_start", l.TimeStart.Format("2006-01-02T15:04:05.000Z")).
		Str("time_end", time.Now().Format("2006-01-02T15:04:05.000Z")).
		Str("latency", fmt.Sprintf("%d ms", time.Since(l.TimeStart).Milliseconds()))

	if len(l.UserCreate) > 0 {
		e = e.Str("user_create", l.UserCreate)
	}

	if l.QuickCtx != nil {
		e.Str("url", l.QuickCtx.Path()).
			RawJSON("req_headers", l.QuickReqHeaders()).
			RawJSON("resp_headers", l.QuickRespHeaders()).
			Int("content_length", l.QuickContentLength()).
			Str("method", l.QuickCtx.Method()).
			Str("host", l.QuickCtx.Host()).
			Str("agent", l.QuickUserAgent()).
			Str("remote_ip", l.QuickIP())

		cType := l.QuickContentType()
		if strings.Contains(cType, "multipart") || strings.Contains(cType, "form-data") {

			var multiForm MultipartForm = MultipartForm{
				Files:  make(map[string][]MultipartFormFile),
				Fields: make(map[string]interface{}),
			}

			if form, err := l.QuickCtx.MultipartForm(); err == nil {
				for key, value := range form.Value {
					multiForm.Fields[key] = value
				}

				for key, files := range form.File {
					for _, file := range files {
						multiForm.Files[key] = append(multiForm.Files[key], MultipartFormFile{
							FileName: file.Filename,
							FileSize: file.Size,
							FileType: file.Header["Content-Type"][0],
						})
					}
				}
			}

			bMultiForm, _ := json.Marshal(&multiForm)
			e.RawJSON("req_body", []byte(bMultiForm))
		} else {

			reqBody := l.QuickCtx.Body()
			if len(reqBody) > 0 {

				if IsJSON(string(reqBody)) {
					e.RawJSON("req_body", reqBody)
				} else {
					e.Str("req_body", string(reqBody))
				}
			}
		}
	}

	if logData.Code != 0 {
		e.Int("status", logData.Code)
	}

	if len(l.QueueMsgBody) > 0 {
		e.Str("queue_msg_body", l.QueueMsgBody)
	}

	if logData.LogData != nil {
		hsLog, _ := json.Marshal(&logData.LogData)
		e.RawJSON("log_data", []byte(hsLog))
	}

	if logData.OtherData != nil {
		hsLog, _ := json.Marshal(&logData.OtherData)
		e.RawJSON("other_data", []byte(hsLog))
	}
}

func JsonToMap(data []byte) (m map[string]interface{}, err error) {
	err = json.Unmarshal(data, &m)
	if err != nil {
		return
	}
	return
}

func MapToJson(m map[string]interface{}) (data []byte, err error) {
	data, err = json.Marshal(m)
	if err != nil {
		return
	}
	return
}

func IsJSON(str string) bool {
	var js json.RawMessage
	return json.Unmarshal([]byte(str), &js) == nil
}
