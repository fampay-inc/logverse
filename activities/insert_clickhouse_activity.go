package activities

import (
	"context"
	"fmt"
	"logverse/config"
	"logverse/model"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/oklog/ulid/v2"
	"go.temporal.io/sdk/activity"
)
var logQuery string = `INSERT INTO temporal_s3_ingest_logs (id, batch_id, file_name, status, table) VALUES (@id, @batchId, @filename, @status, @table)`

func logS3file(ctx context.Context, conn driver.Conn, id, batchId ulid.ULID, filename, status, table string) error {
	err := conn.Exec(
		ctx, logQuery,
		clickhouse.Named("id", id.String()),
		clickhouse.Named("batchId", batchId.String()),
		clickhouse.Named("filename", filename),
		clickhouse.Named("status", status),
		clickhouse.Named("table", table),
	)
	return err
}

func isFileProcessed(ctx context.Context, conn driver.Conn, table, filename string) (bool, error) {
	s3FindFileQuery := "SELECT count(*) FROM temporal_s3_ingest_logs WHERE table = @table and file_name = @file_name and status = 'success'"

	var count uint64
	err := conn.QueryRow(
		ctx, s3FindFileQuery,
		clickhouse.Named("table", table),
		clickhouse.Named("file_name", filename),
	).Scan(&count)

	if err != nil {
		activity.GetLogger(ctx).Error("msg=isFileProcessed query failed, err=%s", err)
		return false, err
	}

	return count > 0, nil
}

func InsertClickhouseActivity(ctx context.Context, input model.InsertClickhouseRowInput, fileType string, args string) error {
	conn, connErr := config.GetClickhouseClient()

	if connErr != nil {
		activity.GetLogger(ctx).Error("Failed to connect to ClickHouse")
		return connErr
	}

	s3Uris := input.Res.GetS3URIs()
	dummy := config.GetConfig().Debug

    var s3IngestQuery string
	switch fileType {
	case string(config.Parquet):
		s3IngestQuery = "INSERT INTO %s SELECT * FROM s3('%s', 'Parquet')"
	case string(config.JSONEachRow):
		s3IngestQuery = "INSERT INTO %s SELECT * FROM s3('%s', 'JSONEachRow')"
	default:
		s3IngestQuery = "INSERT INTO %s SELECT * FROM s3('%s', 'LineAsString')"
	}
	if dummy {
		s3IngestQuery = "INSERT INTO %s (raw) VALUES ('%s')"
	}
	if args != "" {
		s3IngestQuery = fmt.Sprintf("%s SETTINGS %s", s3IngestQuery, args)
	}
	batchId := ulid.Make()

	// Loop over the provided keys and insert each into ClickHouse
	for _, key := range *s3Uris {
		id := ulid.Make()

		// check file already processed
		if ok, _ := isFileProcessed(ctx, conn, input.ServiceTable, key); ok {
			activity.GetLogger(ctx).Info("msg=file previously processed", "filename", key)
			continue
		}

		if err := logS3file(ctx, conn, id, batchId, key, "init", input.ServiceTable); err != nil {
			activity.GetLogger(ctx).Error("Failed to log start for key %s: %v", key, err)
		}

		query := fmt.Sprintf(
			s3IngestQuery,
			input.ServiceTable,
			key,
		)
		if args != "" {
			query = query + " SETTINGS " + args
			activity.GetLogger(ctx).Info("SQL: ", query)
		}
		if err := conn.Exec(ctx, query); err != nil {
			activity.GetLogger(ctx).Error("Failed to execute query for key %s: %w", key, err)
			logS3file(ctx, conn, id, batchId, key, "error", input.ServiceTable)
			return err
		} else {
			logS3file(ctx, conn, id, batchId, key, "success", input.ServiceTable)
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
		"table": input.ServiceTable,
	}).Gauge("log_ingestion_count").Update(float64(count))

	metricsHandler.WithTags(map[string]string{
		"table": input.ServiceTable,
	}).Counter("key_ingestion_count").Inc(int64(len(*s3Uris)))

	return nil
}
