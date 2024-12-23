package workflow

import (
	activity "logverse/activities"
	"logverse/config"
	"logverse/model"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func SyncLogsS3ToCHWorkflow(ctx workflow.Context, input model.S3Query, service string, serviceTable string) error {
	workflow.GetLogger(ctx).Info("SyncLogsS3ToCHWorkflow started", "for bucket", input.Bucket, "for service", service)

	var fetchResult model.S3ListResult

	retryPolicy := &temporal.RetryPolicy{
		InitialInterval:    5 * time.Second,   // Wait 5 seconds before the first retry
		BackoffCoefficient: 2.0,               // Double the wait time between each retry
		MaximumInterval:    300 * time.Second, // Cap the maximum wait time to 5 minutes
		MaximumAttempts:    5,                 // Retry up to 5 times before giving up
	}

	activityOptions := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute * 10, // Allow up to 10 minutes for the activity to complete
		RetryPolicy:         retryPolicy,      // Use the custom retry policy defined above
	}

	ctx = workflow.WithActivityOptions(ctx, activityOptions)

	// Execute the FetchS3KeysActivity
	err := workflow.ExecuteActivity(ctx, activity.FetchS3KeysActivity, input).Get(ctx, &fetchResult)
	if err != nil {
		workflow.GetLogger(ctx).Error("SyncLogsS3ToCHWorkflow failed", "error", err)
		return err
	}

	// Default delay set to 0 minutes
	var delay time.Duration = 0 * time.Minute

	// Check if any keys were fetched
	if fetchResult.GetCount() > 0 {
		// Execute the InsertClickhouseActivity to insert the fetched keys into ClickHouse
		clickHouseInput := model.InsertClickhouseRowInput{
			Res:          fetchResult,
			ServiceTable: serviceTable,
			Service:      service,
		}
		err := workflow.ExecuteActivity(ctx, activity.InsertClickhouseActivity, clickHouseInput).Get(ctx, nil)
		if err != nil {
			workflow.GetLogger(ctx).Error("Failed to insert S3 Keys into Clickhouse", "error", err)
			return err
		}

		workflow.GetLogger(ctx).Info("Processed keys", "count", fetchResult.GetCount(), "cursor", fetchResult.GetCursor())

		if fetchResult.GetCount() < config.S3_LIST_MAX_COUNT {
			workflow.GetLogger(ctx).Info("cursor", fetchResult.GetCursor())
			delay = 5 * time.Minute
		}
	} else {
		// If no keys were fetched, log and set a 5-minute delay
		workflow.GetLogger(ctx).Info("No keys fetched, sleeping for 5 minutes")
		delay = 5 * time.Minute
	}

	workflow.GetLogger(ctx).Info("SyncLogsS3ToCHWorkflow run completed.", "New delay: ", delay)

	workflow.Sleep(ctx, delay)

	// Continue with new input by restarting the workflow
	input.Cursor = fetchResult.GetCursor()
	return workflow.NewContinueAsNewError(ctx, SyncLogsS3ToCHWorkflow, input, service, serviceTable)
}
