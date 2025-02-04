package workflow

import (
	"context"
	"fmt"
	"iter"
	act "logverse/activities"
	"logverse/config"
	"logverse/model"
	"time"

	"github.com/oklog/ulid/v2"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func batchIterator[T any](items []T, batchSize int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		for i := 0; i < len(items); i += batchSize {
			end := i + batchSize
			if end > len(items) {
				end = len(items)
			}
			if !yield(items[i:end]) {
				return
			}
		}
	}
}

// SyncLogsS3ToCHWorkflow synchronizes logs from S3 to ClickHouse for a given service.
// It fetches S3 keys, processes them in batches, and inserts the data into ClickHouse.
// The workflow continues as new after processing, allowing for continuous synchronization.
func SyncLogsS3ToCHWorkflow(ctx workflow.Context, in model.SyncS3LogsWorkflowInp) error {
	logger := workflow.GetLogger(ctx)

	s3Query := in.S3QueryIn
	serTable := in.ServiceTable
	delay := in.Delay
	defaultWait := 5 * time.Minute
	retryWait := 15 * time.Minute

	logger.Info("msg=SyncLogsS3ToCHWorkflow started", "bucket=", s3Query.Bucket, "table=", serTable, "delay=", delay)

	if delay > 0 {
		workflow.Sleep(ctx, delay)
		in.Delay = 0
	}

	var fetchResult model.S3ListResult

	retryPolicy := &temporal.RetryPolicy{
		InitialInterval:    5 * time.Second, // Wait 5 seconds before the first retry
		BackoffCoefficient: 2.0,             // Double the wait time between each retry
		MaximumInterval:    time.Hour,
		MaximumAttempts:    5, // Retry up to 5 times before giving up
	}

	activityOptions := workflow.ActivityOptions{
		StartToCloseTimeout: time.Hour,
		RetryPolicy:         retryPolicy, // Use the custom retry policy defined above
	}

	ctx = workflow.WithActivityOptions(ctx, activityOptions)

	// Execute the FetchS3KeysActivity
	err := workflow.ExecuteActivity(ctx, act.FetchS3KeysActivity, s3Query).Get(ctx, &fetchResult)
	if err != nil {
		logger.Error("SyncLogsS3ToCHWorkflow failed", "error", err)
		return err
	}

	if fetchResult.GetCount() == 0 {
		logger.Info("msg=Zero new files added")
		in.Delay = defaultWait
		return workflow.NewContinueAsNewError(ctx, SyncLogsS3ToCHWorkflow, in)
	}

	// Check if any keys were fetched
	// Process files in batches of 100
	batchSize := 100
	for batch := range batchIterator(fetchResult.Keys, batchSize) {
		clickHouseInput := model.InsertClickhouseRowInput{
			Res: model.S3ListResult{
				Keys:   batch,
				Bucket: fetchResult.Bucket,
			},
			ServiceTable: serTable,
		}

		err := workflow.ExecuteActivity(ctx, act.InsertClickhouseActivity, clickHouseInput).Get(ctx, nil)
		if err != nil {
			logger.Error("Failed to insert S3 Keys into Clickhouse", "error", err)
			return err
		}

		logger.Info("Processed batch", "count", len(batch))
	}

	logger.Info("msg=processed", "file_count=", fetchResult.GetCount(), "cursor=", fetchResult.GetCursor())

	if fetchResult.GetCount() < config.S3_LIST_MAX_COUNT {
		logger.Info("cursor", fetchResult.GetCursor())
		in.Delay = defaultWait
		// This means we have reached the end, here we have edge case with alb logs that
		// causes file created after few minutes, scheduling job to run 1hr after and
		// check for files created after one hour
		if s3Query.StopAt == "" {
			newQuery := s3Query
			newQuery.StopAt = fetchResult.LastKey()
			newQuery.Cursor = fetchResult.FirstKey()

			newIn := in
			newIn.S3QueryIn = newQuery
			newIn.Delay = retryWait

			cId := fmt.Sprintf("%s-%s", in.ServiceTable, ulid.Make().String())
			workflow.ExecuteActivity(ctx, StartSyncLogsS3CHWorkflowActivity, newIn, cId).Get(ctx, nil)
		}
	}

	logger.Info("msg=SyncLogsS3ToCHWorkflow run completed", "new_delay=", in.Delay)

	// Continue with new input by restarting the workflow
	in.S3QueryIn.Cursor = fetchResult.GetCursor()

	if fetchResult.Stop {
		return nil
	}

	return workflow.NewContinueAsNewError(ctx, SyncLogsS3ToCHWorkflow, in)
}

func StartSyncLogsS3CHWorkflowActivity(ctx context.Context, in model.SyncS3LogsWorkflowInp, id string) error {
	cfg := config.GetConfig()
	c, err := client.Dial(client.Options{
		HostPort:  cfg.TemporalAddress,
		Namespace: cfg.TemporalNamespace,
	})
	if err != nil {
		activity.GetLogger(ctx).Error("msg=connection failed temporal server", "err=", err)
	}
	defer c.Close()

	options := client.StartWorkflowOptions{
		ID:        id,
		TaskQueue: config.TaskQueue,
	}

	_, err = c.ExecuteWorkflow(ctx, options, SyncLogsS3ToCHWorkflow, in)

	if err != nil {
		activity.GetLogger(ctx).Error("msg=workflow start failed", "err=", err)
	}

	return nil
}
