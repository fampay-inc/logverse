# Logverse

Logverse is a distributed log ingestion system built with Temporal workflows that automatically synchronizes HTTP access logs from Amazon S3 to ClickHouse for analytics and monitoring purposes.

## 🎯 Primary Goal

Logverse solves the challenge of ingesting large volumes of HTTP access logs stored in S3 (organized by date) into ClickHouse for real-time analytics, monitoring, and observability. The system provides:

- **Automated log ingestion** from S3 to ClickHouse
- **Continuous synchronization** with resumable workflows
- **Batch processing** for optimal performance
- **Error handling and retry mechanisms**
- **Monitoring and metrics** via Prometheus
- **Distributed processing** using Temporal workflows

## 🏗️ Architecture Overview

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│                 │    │                  │    │                 │
│   Amazon S3     │───▶│    Logverse      │───▶│   ClickHouse    │
│  (Access Logs)  │    │   (Temporal)     │    │   (Analytics)   │
│                 │    │                  │    │                 │
└─────────────────┘    └──────────────────┘    └─────────────────┘
         │                       │                       │
         │                       │                       │
    Date-wise                Workflows &              Time-series
    organization              Activities               analytics
```

### Components

1. **Temporal Worker** (`worker/main.go`) - Executes workflows and activities
2. **Workflow Engine** (`workflow/workflow.go`) - Orchestrates the ingestion process
3. **Activities** (`activities/`) - Handles S3 operations and ClickHouse insertions
4. **Configuration** (`config/`) - Manages connections and settings
5. **Client** (`init/main.go`) - Triggers new ingestion workflows

## 🔄 How It Works

### Workflow Process

1. **Initialization**: Start a workflow for a specific service and S3 path pattern
2. **S3 Discovery**: Fetch available log files from S3 using pagination
3. **Batch Processing**: Process files in batches of 100 for optimal performance
4. **ClickHouse Insertion**: Insert log data into the specified ClickHouse table
5. **Continuation**: Automatically continue processing new files as they arrive
6. **Edge Case Handling**: Handle delayed log files (common with ALB logs)

### Key Features

- **Resumable Processing**: Uses cursors to resume from where it left off
- **Duplicate Prevention**: Tracks processed files to avoid re-ingestion
- **Multiple File Formats**: Supports Parquet, JSONEachRow, and LineAsString
- **Monitoring**: Built-in metrics and logging with Sentry integration
- **Scalable**: Distributed processing across multiple workers

## 📁 Project Structure

```
logverse/
├── activities/           # Temporal activities
│   ├── fetch_keys_activity.go    # S3 file discovery
│   └── insert_clickhouse_activity.go  # ClickHouse operations
├── config/              # Configuration management
│   ├── aws.go          # S3 client setup
│   ├── clickhouse.go   # ClickHouse client setup
│   ├── config.go       # Main configuration
│   ├── constants.go    # File format constants
│   ├── logger.go       # Logging setup
│   ├── metrics.go      # Prometheus metrics
│   └── tracer.go       # OpenTelemetry tracing
├── model/              # Data models
│   ├── input.go        # Input structures
│   ├── query.go        # Query parameters
│   └── result.go       # Result structures
├── workflow/           # Temporal workflows
│   └── workflow.go     # Main synchronization workflow
├── worker/             # Temporal worker
│   └── main.go         # Worker entry point
├── init/               # Client for starting workflows
│   └── main.go         # CLI tool
└── README.md           # This file
```

## 🚀 Getting Started

### Prerequisites

- Go 1.23+
- Temporal Server
- ClickHouse Database
- AWS S3 Access
- Docker (optional)

### Environment Variables

```bash
# Application
NAME=Logverse
APP_ENV=prod
DEBUG=false
LOG_LEVEL=INFO

# Temporal
TEMPORAL_ADDRESS=127.0.0.1:7233
TEMPORAL_NAMESPACE=default

# ClickHouse
CLICKHOUSE_DB_ADDRESS=127.0.0.1:9000
CLICKHOUSE_DB_USERNAME=default
CLICKHOUSE_DB_PASSWORD=
CLICKHOUSE_DB_DATABASE=default

# Monitoring (Optional)
SENTRY_DSN=https://your-sentry-dsn
```

### Database Setup

Create the required ClickHouse tables:

```sql
-- Log ingestion tracking table
CREATE TABLE temporal_s3_ingest_logs (
    id String,
    batch_id String,
    file_name String,
    status String,
    table String,
    created_at DateTime DEFAULT now()
) ENGINE = MergeTree()
ORDER BY created_at;

-- Your service logs table (example for HTTP access logs)
CREATE TABLE your_service_logs (
    timestamp DateTime,
    method String,
    url String,
    status_code Int32,
    response_time Float64,
    ip String,
    user_agent String,
    raw String  -- For LineAsString format
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY timestamp;
```

### Installation & Running

#### Option 1: Local Development

```bash
# Clone the repository
git clone <repository-url>
cd logverse

# Install dependencies
go mod download

# Start the Temporal worker
go run worker/main.go

# In another terminal, start a workflow
go run init/main.go \
  --s3-bucket your-logs-bucket \
  --path-pattern service-logs/2024/01/ \
  --service_table your_service_logs \
  --file_type LineAsString
```

#### Option 2: Docker

```bash
# Build the Docker image
docker build -t logverse .

# Run the worker
docker run -d \
  --name logverse-worker \
  -e TEMPORAL_ADDRESS=temporal:7233 \
  -e CLICKHOUSE_DB_ADDRESS=clickhouse:9000 \
  logverse

# Start a workflow
docker run --rm \
  -e TEMPORAL_ADDRESS=temporal:7233 \
  logverse /var/run/client \
  --s3-bucket your-logs-bucket \
  --path-pattern service-logs/2024/01/ \
  --service_table your_service_logs
```

## 🔧 Usage Examples

### Basic Log Ingestion

```bash
# Ingest HTTP access logs for a specific service
go run init/main.go \
  --s3-bucket production-logs \
  --path-pattern access-logs/api-service/2024/01/15/ \
  --service_table api_service_access_logs \
  --file_type LineAsString
```

### Parquet File Ingestion

```bash
# Ingest structured Parquet files
go run init/main.go \
  --s3-bucket analytics-logs \
  --path-pattern processed-logs/web-service/ \
  --service_table web_service_logs \
  --file_type Parquet
```

### JSON Logs with Custom Settings

```bash
# Ingest JSON logs with ClickHouse settings
go run init/main.go \
  --s3-bucket app-logs \
  --path-pattern json-logs/mobile-api/ \
  --service_table mobile_api_logs \
  --file_type JSONEachRow \
  --args "input_format_skip_unknown_fields=1"
```

### Resume from Specific Point

```bash
# Resume processing from a specific S3 key
go run init/main.go \
  --s3-bucket logs \
  --path-pattern service-logs/2024/01/ \
  --cursor service-logs/2024/01/15/access.log.gz \
  --service_table service_logs
```

### Logging

Structured logging with configurable levels:
- Activity progress and errors
- File processing status
- Performance metrics
- Error traces with Sentry integration

### Tracing

OpenTelemetry integration provides:
- End-to-end workflow tracing
- Activity execution spans
- Performance bottleneck identification

## 🎛️ Configuration Options

### File Types

- **LineAsString**: Raw log lines (default for access logs)
- **Parquet**: Structured columnar format
- **JSONEachRow**: JSON lines format

### Workflow Parameters

| Parameter | Description | Required | Default |
|-----------|-------------|----------|---------|
| `s3-bucket` | S3 bucket containing logs | Yes | - |
| `path-pattern` | S3 prefix/path to process | Yes | - |
| `service_table` | ClickHouse table name | Yes | - |
| `cursor` | Starting point for processing | No | "" |
| `file_type` | Log file format | No | LineAsString |
| `args` | ClickHouse settings | No | "" |
| `workflow_prefix` | Custom workflow ID prefix | No | - |

### Processing Behavior

- **Batch Size**: 100 files per batch (configurable in code)
- **Max S3 Keys**: 1000 keys per S3 API call
- **Default Wait**: 5 minutes between processing cycles
- **Retry Wait**: 20 minutes for edge case handling
- **Retry Policy**: Exponential backoff with 5 maximum attempts

## 🔍 Common Use Cases

### 1. HTTP Access Log Analytics

```bash
# Daily ingestion of web server access logs
go run init/main.go \
  --s3-bucket web-access-logs \
  --path-pattern nginx-logs/$(date +%Y/%m/%d)/ \
  --service_table web_access_logs
```

### 2. Application Load Balancer Logs

```bash
# ALB access logs (handles delayed file creation)
go run init/main.go \
  --s3-bucket alb-logs \
  --path-pattern AWSLogs/123456789/elasticloadbalancing/us-east-1/$(date +%Y/%m/%d)/ \
  --service_table alb_access_logs \
  --file_type LineAsString
```

### 3. API Gateway Logs

```bash
# API Gateway execution logs
go run init/main.go \
  --s3-bucket api-gateway-logs \
  --path-pattern execution-logs/api-v1/$(date +%Y/%m/%d)/ \
  --service_table api_gateway_logs \
  --file_type JSONEachRow
```

## 🛠️ Development

### Building

```bash
# Build worker
go build -o worker worker/main.go

# Build client
go build -o client init/main.go

# Build with Docker
docker build -t logverse .

### Adding New File Formats

1. Add format constant in `config/constants.go`
2. Update switch statement in `activities/insert_clickhouse_activity.go`
3. Test with your specific log format

## 🚨 Troubleshooting

### Common Issues

**Workflow not processing files**
- Check S3 permissions and bucket access
- Verify path-pattern matches your S3 structure
- Ensure ClickHouse table exists

**Files being reprocessed**
- Check `temporal_s3_ingest_logs` table for duplicate entries
- Verify unique constraints on filename tracking

**ClickHouse insertion errors**
- Validate table schema matches log format
- Check ClickHouse user permissions
- Review error logs for specific SQL errors

**Performance issues**
- Monitor batch size and processing times
- Check S3 and ClickHouse connection limits
- Scale Temporal workers horizontally

### Debugging

Enable debug mode:
```bash
export DEBUG=true
go run worker/main.go
```

Check Temporal UI:
- Workflow execution history
- Activity retry attempts
- Error stack traces

## 📈 Scaling Considerations

- **Horizontal Scaling**: Deploy multiple workers for increased throughput
- **Batch Optimization**: Adjust batch sizes based on file sizes and processing time
- **Resource Allocation**: Monitor CPU/memory usage during peak ingestion periods
- **Database Tuning**: Optimize ClickHouse for your specific query patterns

## 🤝 Contributing

1. Follow Go best practices and project structure
2. Add tests for new functionality
3. Update documentation for configuration changes
4. Ensure backward compatibility for existing workflows