package workflow

import (
	"iter"
	activity "logverse/activities"
	"logverse/config"
	"logverse/model"
	"time"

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
func SyncLogsS3ToCHWorkflow(ctx workflow.Context, input model.S3Query, service string, serviceTable string) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("SyncLogsS3ToCHWorkflow started", "for bucket", input.Bucket, "for service", service)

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
	err := workflow.ExecuteActivity(ctx, activity.FetchS3KeysActivity, input).Get(ctx, &fetchResult)
	if err != nil {
		logger.Error("SyncLogsS3ToCHWorkflow failed", "error", err)
		return err
	}

	// Default delay set to 0 minutes
	var delay time.Duration = 0 * time.Minute

	// Check if any keys were fetched
	if fetchResult.GetCount() > 0 {
		// Process files in batches of 100
		batchSize := 100
		for batch := range batchIterator(fetchResult.Keys, batchSize) {
			clickHouseInput := model.InsertClickhouseRowInput{
				Res: model.S3ListResult{
					Keys:   batch,
					Bucket: fetchResult.Bucket,
				},
				ServiceTable: serviceTable,
				Service:      service,
			}

			err := workflow.ExecuteActivity(ctx, activity.InsertClickhouseActivity, clickHouseInput).Get(ctx, nil)
			if err != nil {
				logger.Error("Failed to insert S3 Keys into Clickhouse", "error", err)
				return err
			}

			logger.Info("Processed batch", "count", len(batch))
		}

		logger.Info("Processed keys", "count", fetchResult.GetCount(), "cursor", fetchResult.GetCursor())

		if fetchResult.GetCount() < config.S3_LIST_MAX_COUNT {
			logger.Info("cursor", fetchResult.GetCursor())
			delay = 5 * time.Minute
		}
	} else {
		logger.Info("No keys fetched, sleeping for 5 minutes")
		delay = 5 * time.Minute
	}

	logger.Info("SyncLogsS3ToCHWorkflow run completed.", "New delay: ", delay)

	workflow.Sleep(ctx, delay)

	// Continue with new input by restarting the workflow
	input.Cursor = fetchResult.GetCursor()
	return workflow.NewContinueAsNewError(ctx, SyncLogsS3ToCHWorkflow, input, service, serviceTable)
}
