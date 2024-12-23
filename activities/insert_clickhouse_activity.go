package activities

import (
	"context"
	"fmt"
	"logverse/config"
	"logverse/model"

	"go.temporal.io/sdk/activity"
)

func InsertClickhouseActivity(ctx context.Context, input model.InsertClickhouseRowInput) error {
	conn, connErr := config.GetClickhouseClient()

	if connErr != nil {
		activity.GetLogger(ctx).Error("Failed to connect to ClickHouse")
		return connErr
	}

	s3Uris := input.Res.GetS3URIs()

	// Loop over the provided keys and insert each into ClickHouse
	for _, key := range *s3Uris {
		query := fmt.Sprintf(
			"INSERT INTO %s SELECT * FROM s3('%s', 'LineAsString')",
			input.ServiceTable,
			key,
		)
		if err := conn.Exec(ctx, query); err != nil {
			activity.GetLogger(ctx).Error("Failed to execute query for key %s: %w", key, err)
			return err
		}
	}

	// Query to get the row count from the table after insertion
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s", input.ServiceTable)
	var count uint64
	if err := conn.QueryRow(ctx, countQuery).Scan(&count); err != nil {
		activity.GetLogger(ctx).Error("Failed to get row count for table %s: %w", input.ServiceTable, err)
		return err
	}

	// Update the metrics with service and table information
	metricsHandler := activity.GetMetricsHandler(ctx)
	metricsHandler.WithTags(map[string]string{
		"service": input.Service,
		"table":   input.ServiceTable,
	}).Gauge("log_ingestion_count").Update(float64(count))

	metricsHandler.WithTags(map[string]string{
		"service": input.Service,
		"table":   input.ServiceTable,
	}).Counter("log_ingestion_count").Inc(int64(len(*s3Uris)))

	return nil
}
