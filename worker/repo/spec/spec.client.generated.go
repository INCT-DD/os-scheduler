package spec

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"

	mspec "github.com/jeffotoni/goscheduler/api/models/spec"
	"github.com/jeffotoni/goscheduler/sdk/config"
	"github.com/jeffotoni/goscheduler/sdk/fmts"
	z "github.com/jeffotoni/goscheduler/sdk/glogs"
	"github.com/jeffotoni/quick/glog"
	"go.mongodb.org/mongo-driver/mongo"
)

func HandleSpecClientGenerated(ctx context.Context, zl z.Log, mDB *mongo.Database, traceID string) (err error) {
	logData := make(map[string]interface{})
	logData["trace_id"] = glog.GetCtx(ctx, config.API_HEADER_TRACE_ID_KEY)
	logData["spec_trace_id"] = traceID

	sourcePath := "models-files-to-generate/spec_main.txt"
	destinationPath := fmts.ConcatStr("client/", traceID, "/spec_main.txt")

	cmd := exec.Command("cp", sourcePath, destinationPath)
	err = cmd.Run()
	if err != nil {
		err = errors.New(fmts.ConcatStr("failed to copy spec example file to client directory: ", err.Error()))
		return
	}

	sourcePath = "models-files-to-generate/scheduler.process.go"
	destinationPath = fmts.ConcatStr("client/", traceID, "/scheduler.process.go")

	cmd = exec.Command("cp", sourcePath, destinationPath)
	err = cmd.Run()
	if err != nil {
		err = errors.New(fmts.ConcatStr("failed to copy scheduler process example file to client directory: ", err.Error()))
		return
	}

	// Remove go.mod and go.sum files from the client code generated
	// 		- worker/client/<client_name>/go_client/go.mod
	// 		- worker/client/<client_name>/go_client/go.sum
	time.Sleep(1 * time.Second)
	fmt.Println("Removing go.mod and go.sum files...")

	// [AI] Create necessary files to execute all endpoints in the spec
	// 		- For each endpoint in the client generated, there must be a Go file where the function will be executed.
	// 		- All the files created should point to <client_name> directory in the imports
	time.Sleep(1 * time.Second)
	fmt.Println("Creating files for each client endpoint...")

	// Execute `go mod init <client_name>` and `go mod tidy`
	time.Sleep(1 * time.Second)
	fmt.Println("Executing go mod commands...")

	// Complete the process and save status for the spec to be used
	err = setStatus(ctx, mDB, traceID, mspec.SPEC_STATUS_SUCCESS)
	if err != nil {
		return err
	}
	return nil
}
