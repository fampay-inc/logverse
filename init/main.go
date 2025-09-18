package main

import (
	"context"
	"flag"
	"fmt"
	"logverse/config"
	"logverse/model"
	"logverse/workflow"
	"time"

	"github.com/getsentry/sentry-go"
	"go.temporal.io/sdk/client"
)

var release string = "unreleased"

func main() {
	cfg := config.GetConfig()
	cfg.Release = release

	logger := config.GetLogger()
	config.InitTracer(cfg)
	defer sentry.Flush(2 * time.Second)
	// Panic recovery
	panicked := true
	defer func() {
		if r := recover(); r != nil || panicked {
			err := fmt.Errorf("panic: %v", r)
			sentry.CaptureException(err)
			panic(err)
		}
	}()

	// CLI flags for entrypoint
	bucket := flag.String("s3-bucket", "", "Name of the S3 bucket")
	pathPattern := flag.String("path-pattern", "", "Path pattern to process in the S3 bucket")
	cursor := flag.String("cursor", "", "Cursor for starting point in the S3 path (optional)")
	service_table := flag.String("service_table", "", "Name of the ClickHouse table to insert in for service")
	workflow_prefix := flag.String("workflow_prefix", "", "Workflow Prefix [OPTIONAL]")
	fileType := flag.String("file_type", string(config.LineAsString), "Specify the file type: 'LineAsString' (default) or 'Parquet' or 'JSONEachRow'")
	args := flag.String("args", "", "Additional arguments for ClickHouse insertion [OPTIONAL]")
	flag.Parse()

	// ONLY Bucket, pathPattern, Service Name and Service Table is required. Cursor can be empty, it will then start from Path Pattern
	if *bucket == "" || *pathPattern == "" || *service_table == "" {
		logger.Fatal("Missing required flags: --s3-bucket, --path-pattern, --service and --service_table are mandatory")
	}

	var workflowID string
	if *workflow_prefix != "" {
		workflowID = *workflow_prefix + *service_table
	} else {
		workflowID = "fetch-S3-keys-" + *service_table
	}

	input := model.S3Query{
		Bucket:   *bucket,
		S3Prefix: *pathPattern,
		Cursor:   *cursor,
	}

	in := model.SyncS3LogsWorkflowInp{
		S3QueryIn:    input,
		ServiceTable: *service_table,
		Delay:        0 * time.Minute,
		FileType: *fileType,
		Args: *args,
	}

	options := client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: config.TaskQueue,
	}

	c, err := client.Dial(client.Options{
		HostPort:  cfg.TemporalAddress,
		Namespace: cfg.TemporalNamespace,
	})
	if err != nil {
		logger.Fatal("Unable to create client:", err)
	}
	defer c.Close()

	workflowRun, err := c.ExecuteWorkflow(context.Background(), options, workflow.SyncLogsS3ToCHWorkflow, in)
	if err != nil {
		logger.Fatalf("Unable to start ManageS3Keys workflow: %v", err)
	}

	logger.Infof("Started workflow\nWorkflowID: %s\nRunID: %s", workflowRun.GetID(), workflowRun.GetRunID())

	// Set panicked false
	panicked = false

	logger.Info("Workflow started successfully. Exiting client script.")
}
