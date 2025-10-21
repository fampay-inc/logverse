# Logverse
This repository primarily contains the scripts for Temporal workflows and activties required by Logverse

Example Script running
```bash
 go run ./init/main.go --s3-bucket logs \
--path-pattern path/to-logs/ \
--service xyz-service \
--service_table xyz_service_logs
```