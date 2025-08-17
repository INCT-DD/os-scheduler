package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os/exec"
)

func execCommand(ctx context.Context, schedulerProcess SchedulerProcess, spec *Spec) (err error) {
	data := map[string]interface{}{
		"spec": map[string]interface{}{
			"headers":   spec.Headers,
			"url":       spec.URL,
			"endpoints": spec.Endpoints,
		},
		"scheduler_process": map[string]interface{}{
			"method":       schedulerProcess.Method,
			"endpoint":     schedulerProcess.Endpoint,
			"query_params": schedulerProcess.QueryParams,
			"url_params":   schedulerProcess.UrlParams,
			"req_body":     schedulerProcess.ReqBody,
		},
	}

	dataB, err := json.Marshal(&data)
	if err != nil {
		return
	}

	// Executing compiled Go binary of the main.go script
	cmd := exec.Command("./client")

	// cmd.Dir is required when executing command with Go
	cmd.Dir = "client/" + spec.TraceID + "/bin"

	cmd.Stdin = bytes.NewReader(dataB)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return
	}

	var parsed interface{}
	err = json.Unmarshal(output, &parsed)
	if err != nil {
		return
	}
	return
}
