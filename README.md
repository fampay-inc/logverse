# Logverse
This repository primarily contains the scripts for Temporal workflows and activties required by Logverse

Example Script running
```bash
 go run ./init/main.go --s3-bucket uat-internal-lb-clickhouse-logs \
--path-pattern AWSLogs/661238243294/elasticloadbalancing/ap-south-1/ \
--service westeros
--service_table westeros_alb_logs
```